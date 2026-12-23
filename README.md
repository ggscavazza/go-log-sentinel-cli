<div align="center">

# `go-log-sentinel-cli` — Concurrent Server Log Analyzer (Go)

**Streaming Worker Pool · 5xx Spike Detection · P95/P99 Latency Percentiles · Top Suspicious IPs**

[![CI](https://img.shields.io/badge/CI-GitHub%20Actions-2088FF?style=flat-square&logo=githubactions&logoColor=white)](./.github/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)

</div>

---

## 🇺🇸 English
Zero-dependency Go CLI that streams server access logs (`<IP> <STATUS> <LATENCY_MS> <PATH>`) through a bounded worker pool to compute 5xx error rates, P95/P99 latencies, and top client IPs.

```bash
go vet ./...
go test -race ./...
go run ./cmd/log-sentinel -file access.log -workers 8 -format json
```

## 🇵🇹/🇧🇷 Português
CLI em Go puro (sem dependências externas) que processa logs em *streaming* com *worker pool* concorrente, calculando taxa de erros 5xx, latências P95/P99 e IPs mais ativos.

```bash
go vet ./...
go test -race ./...
go run ./cmd/log-sentinel -file access.log -workers 8 -format text
```
