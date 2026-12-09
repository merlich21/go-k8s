FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY ./cmd/service/ .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates && adduser -D -g '' appuser
WORKDIR /app
COPY --from=builder /app/service .
USER appuser
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=30s --start-period=5s --retries=3 CMD [ "wget -q -O /dev/null http://localhost:8080/healthz || exit 1" ]
ENTRYPOINT [ "./service" ]







# CGO_ENABLED=1 (или просто CGO_ENABLED) — cgo включён. Это значит, что Go-код сможет вызывать функции из C-библиотек и встраивать C-код в итоговый бинарник. Сборка может зависеть от наличия C-компилятора и системных библиотек целевой платформы

# С помощью -ldflags можно убрать отладочную информацию, что значительно сокращает размер файла:
#     -s — убирает таблицу символов;
#     -w — удаляет отладочную информацию в формате DWARF.

# Флаг -trimpath в команде go build удаляет из скомпилированного бинарного файла абсолютные пути к исходным файлам и зависимостям, которые использовались при сборке.

