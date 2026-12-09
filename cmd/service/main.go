package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

type Metric struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
	DeviceID  string  `json:"device_id,omitempty"`
}

type Stats struct {
	WindowSize      int     `json:"window_size"`
	WindowCount     int     `json:"window_count"`
	TotalCount      int64   `json:"total_count"`
	AvgRPS          float64 `json:"avg_rps"`
	StdRPS          float64 `json:"std_rps"`
	LastRPS         float64 `json:"last_rps"`
	LastZ           float64 `json:"last_z"`
	LastIsAnomaly   bool    `json:"last_is_anomaly"`
	AnomalyCount    int64   `json:"anomaly_count"`
	AnomalyRate     float64 `json:"anomaly_rate"`
	UpdatedUnixNano int64   `json:"updated_unix_nano"`
}

type Ring struct {
	mu    sync.Mutex
	buf   []float64
	size  int
	idx   int
	count int
	sum   float64
	sumSq float64
}

func NewRing(n int) *Ring { return &Ring{buf: make([]float64, n), size: n} }

func (r *Ring) Add(x float64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.count < r.size {
		r.buf[r.idx] = x
		r.sum += x
		r.sumSq += x * x
		r.idx = (r.idx + 1) % r.size
		r.count++
		return
	}

	old := r.buf[r.idx]
	r.buf[r.idx] = x
	r.sum += x - old
	r.sumSq += x*x - old*old
	r.idx = (r.idx + 1) % r.size
}

func (r *Ring) Snapshot() (count int, avg, std float64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.count == 0 {
		return 0, 0, 0
	}
	c := float64(r.count)
	avg = r.sum / c
	variance := (r.sumSq / c) - (avg * avg)
	if variance < 0 {
		variance = 0
	}
	std = math.Sqrt(variance)
	return r.count, avg, std
}

var (
	reqTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "http_requests_total", Help: "Total HTTP requests"},
		[]string{"path", "method", "code"},
	)
	ingestLatency = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "ingest_latency_ms",
			Help:    "Latency of /ingest handler in milliseconds",
			Buckets: prometheus.ExponentialBuckets(1, 2, 12),
		},
	)
	metricsIngested = prometheus.NewCounter(
		prometheus.CounterOpts{Name: "metrics_ingested_total", Help: "Total ingested metrics"},
	)
	anomaliesTotal = prometheus.NewCounter(
		prometheus.CounterOpts{Name: "anomalies_total", Help: "Total anomalies detected"},
	)
	rollingAvgGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{Name: "rolling_avg_rps", Help: "Rolling average RPS"},
	)
	rollingStdGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{Name: "rolling_std_rps", Help: "Rolling stddev RPS"},
	)
	anomalyRateGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{Name: "anomaly_rate", Help: "Anomaly rate (anomalies/total)"},
	)
	queueLenGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{Name: "ingest_queue_len", Help: "Length of internal ingest queue"},
	)
)

func init() {
	prometheus.MustRegister(
		reqTotal,
		ingestLatency,
		metricsIngested,
		anomaliesTotal,
		rollingAvgGauge,
		rollingStdGauge,
		anomalyRateGauge,
		queueLenGauge,
	)
}

type App struct {
	rdb *redis.Client

	window *Ring
	inCh   chan Metric

	statsMu sync.RWMutex
	stats   Stats

	ctx    context.Context
	cancel context.CancelFunc

	zThreshold float64
	cacheTTL   time.Duration
}

func main() {
	port := getenv("PORT", "8080")
	redisAddr := getenv("REDIS_ADDR", "redis-master:6379")

	windowSize := getenvInt("WINDOW_SIZE", 50)
	zThreshold := getenvFloat("ANOMALY_Z", 2.0)
	queueSize := getenvInt("QUEUE_SIZE", 8192)
	cacheTTL := time.Duration(getenvInt("CACHE_TTL_SECONDS", 30)) * time.Second

	rdb := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		MinIdleConns: 2,
		PoolSize:     50,
	})

	ctx, cancel := context.WithCancel(context.Background())
	app := &App{
		rdb:        rdb,
		window:     NewRing(windowSize),
		inCh:       make(chan Metric, queueSize),
		ctx:        ctx,
		cancel:     cancel,
		zThreshold: zThreshold,
		cacheTTL:   cacheTTL,
		stats: Stats{
			WindowSize: windowSize,
		},
	}

	go app.worker()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", app.wrap(app.healthz))
	mux.HandleFunc("/ingest", app.wrap(app.ingest))
	mux.HandleFunc("/analyze", app.wrap(app.analyze))
	mux.Handle("/metrics", promhttp.Handler())

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("starting on :%s (redis=%s, window=%d, z=%.2f, queue=%d)",
		port, redisAddr, windowSize, zThreshold, queueSize)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) worker() {
	for {
		select {
		case <-a.ctx.Done():
			return
		case m := <-a.inCh:
			queueLenGauge.Set(float64(len(a.inCh)))

			a.window.Add(m.RPS)
			wCount, avg, std := a.window.Snapshot()

			z := 0.0
			isAnomaly := false
			if std > 0 {
				z = (m.RPS - avg) / std
				if math.Abs(z) > a.zThreshold {
					isAnomaly = true
					anomaliesTotal.Inc()
				}
			}

			a.statsMu.Lock()
			a.stats.TotalCount++
			a.stats.WindowCount = wCount
			a.stats.LastRPS = m.RPS
			a.stats.AvgRPS = avg
			a.stats.StdRPS = std
			a.stats.LastZ = z
			a.stats.LastIsAnomaly = isAnomaly
			if isAnomaly {
				a.stats.AnomalyCount++
			}
			if a.stats.TotalCount > 0 {
				a.stats.AnomalyRate = float64(a.stats.AnomalyCount) / float64(a.stats.TotalCount)
			}
			a.stats.UpdatedUnixNano = time.Now().UnixNano()
			snapshot := a.stats
			a.statsMu.Unlock()

			rollingAvgGauge.Set(snapshot.AvgRPS)
			rollingStdGauge.Set(snapshot.StdRPS)
			anomalyRateGauge.Set(snapshot.AnomalyRate)

			b, _ := json.Marshal(snapshot)
			_ = a.rdb.Set(context.Background(), "stats:latest", b, a.cacheTTL).Err()
		}
	}
}

func (a *App) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (a *App) ingest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		ingestLatency.Observe(float64(time.Since(start).Milliseconds()))
	}()

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var m Metric
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if m.Timestamp == 0 {
		m.Timestamp = time.Now().Unix()
	}

	metricsIngested.Inc()

	select {
	case a.inCh <- m:
		queueLenGauge.Set(float64(len(a.inCh)))
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"queued"}`))
	default:
		http.Error(w, "queue full", http.StatusServiceUnavailable)
	}
}

func (a *App) analyze(w http.ResponseWriter, r *http.Request) {
	val, err := a.rdb.Get(r.Context(), "stats:latest").Bytes()
	if err == nil && len(val) > 0 {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(val)
		return
	}

	a.statsMu.RLock()
	s := a.stats
	a.statsMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s)
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.code = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (a *App) wrap(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, code: 200}
		h(sw, r)
		reqTotal.WithLabelValues(r.URL.Path, r.Method, fmt.Sprintf("%d", sw.code)).Inc()
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func getenvInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

func getenvFloat(k string, def float64) float64 {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}
