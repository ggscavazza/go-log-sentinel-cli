package analyzer

import (
	"strings"
	"testing"
)

func TestAnalyzeComputesMetricsAndTopIPs(t *testing.T) {
	raw := strings.Join([]string{
		"10.0.0.1 200 10 /health",
		"10.0.0.1 500 200 /orders",
		"10.0.0.2 200 50 /users",
		"10.0.0.1 503 300 /orders",
		"malformed line",
	}, "\n")

	report, err := Analyze(strings.NewReader(raw), 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.TotalRequests != 4 {
		t.Fatalf("expected 4 valid requests, got %d", report.TotalRequests)
	}
	if report.InvalidLines != 1 {
		t.Fatalf("expected 1 invalid line, got %d", report.InvalidLines)
	}
	if report.Error5xxCount != 2 {
		t.Fatalf("expected 2 5xx errors, got %d", report.Error5xxCount)
	}
	if len(report.TopIPs) == 0 || report.TopIPs[0].IP != "10.0.0.1" || report.TopIPs[0].Count != 3 {
		t.Fatalf("unexpected top IPs: %+v", report.TopIPs)
	}
	if report.P99LatencyMs < 200 {
		t.Fatalf("expected P99 >= 200, got %d", report.P99LatencyMs)
	}
}
