$ts = Get-Date -Format "yyyyMMdd_HHmmss"
New-Item -ItemType Directory -Force logs | Out-Null

kubectl -n go-ai get pods -o wide | Out-File -Encoding utf8 "logs\pods_$ts.txt"
kubectl -n go-ai get hpa -o wide | Out-File -Encoding utf8 "logs\hpa_get_$ts.txt"
kubectl -n go-ai describe hpa go-ai-hpa | Out-File -Encoding utf8 "logs\hpa_describe_$ts.txt"
kubectl -n go-ai get events --sort-by=.lastTimestamp | Out-File -Encoding utf8 "logs\events_go-ai_$ts.txt"
kubectl -n go-ai logs deploy/go-ai-service --tail=500 | Out-File -Encoding utf8 "logs\go_service_logs_$ts.txt"
kubectl -n go-ai logs statefulset/redis-master --tail=200 | Out-File -Encoding utf8 "logs\redis_master_logs_$ts.txt"
