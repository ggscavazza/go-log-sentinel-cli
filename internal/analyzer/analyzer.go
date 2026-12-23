package analyzer

import (
	"bufio"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Entry represents one parsed access log line: "<IP> <STATUS> <LATENCY_MS> <PATH>".
type Entry struct {
	IP        string
	Status    int
	LatencyMs int
	Path      string
}

// IPCount tracks request volume for a single client IP.
type IPCount struct {
	IP    string `json:"ip"`
	Count int    `json:"count"`
}

// Report aggregates error rates, latency percentiles, and top client IPs.
type Report struct {
	TotalRequests int       `json:"total_requests"`
	Error5xxCount int       `json:"error_5xx_count"`
	Error5xxRate  float64   `json:"error_5xx_rate"`
	P95LatencyMs  int       `json:"p95_latency_ms"`
	P99LatencyMs  int       `json:"p99_latency_ms"`
	TopIPs        []IPCount `json:"top_ips"`
	InvalidLines  int       `json:"invalid_lines"`
}

// ParseLine parses a space-delimited log line into an Entry.
func ParseLine(line string) (Entry, bool) {
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return Entry{}, false
	}
	status, err := strconv.Atoi(fields[1])
	if err != nil {
		return Entry{}, false
	}
	latency, err := strconv.Atoi(fields[2])
	if err != nil || latency < 0 {
		return Entry{}, false
	}
	return Entry{
		IP:        fields[0],
		Status:    status,
		LatencyMs: latency,
		Path:      fields[3],
	}, true
}

// Analyze streams lines from r through a bounded worker pool and returns a Report.
func Analyze(r io.Reader, workers int) (Report, error) {
	if workers < 1 {
		workers = 1
	}

	lines := make(chan string, workers*4)
	results := make(chan struct {
		entry Entry
		ok    bool
	}, workers*4)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for line := range lines {
				entry, ok := ParseLine(line)
				results <- struct {
					entry Entry
					ok    bool
				}{entry: entry, ok: ok}
			}
		}()
	}

	var scanErr error
	go func() {
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			trimmed := strings.TrimSpace(scanner.Text())
			if trimmed != "" {
				lines <- trimmed
			}
		}
		scanErr = scanner.Err()
		close(lines)
		wg.Wait()
		close(results)
	}()

	var report Report
	latencies := make([]int, 0, 128)
	ipCounts := make(map[string]int)

	for res := range results {
		if !res.ok {
			report.InvalidLines++
			continue
		}
		report.TotalRequests++
		if res.entry.Status >= 500 && res.entry.Status <= 599 {
			report.Error5xxCount++
		}
		latencies = append(latencies, res.entry.LatencyMs)
		ipCounts[res.entry.IP]++
	}

	if report.TotalRequests > 0 {
		report.Error5xxRate = float64(report.Error5xxCount) / float64(report.TotalRequests)
		sort.Ints(latencies)
		report.P95LatencyMs = percentile(latencies, 0.95)
		report.P99LatencyMs = percentile(latencies, 0.99)
	}

	report.TopIPs = topIPs(ipCounts, 5)
	return report, scanErr
}

func percentile(sorted []int, p float64) int {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func topIPs(counts map[string]int, limit int) []IPCount {
	items := make([]IPCount, 0, len(counts))
	for ip, c := range counts {
		items = append(items, IPCount{IP: ip, Count: c})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].IP < items[j].IP
	})
	if len(items) > limit {
		return items[:limit]
	}
	return items
}
