package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ggscavazza/go-log-sentinel-cli/internal/analyzer"
)

func main() {
	filePath := flag.String("file", "", "Path to access log file (defaults to stdin)")
	workers := flag.Int("workers", 4, "Number of concurrent parser workers")
	format := flag.String("format", "text", "Output format: text or json")
	flag.Parse()

	var reader io.Reader = os.Stdin
	if *filePath != "" {
		f, err := os.Open(*filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to open file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		reader = f
	}

	report, err := analyzer.Analyze(reader, *workers)
	if err != nil {
		fmt.Fprintf(os.Stderr, "analysis error: %v\n", err)
		os.Exit(1)
	}

	if *format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		return
	}

	fmt.Printf("Total Requests: %d (invalid: %d)\n", report.TotalRequests, report.InvalidLines)
	fmt.Printf("5xx Errors:     %d (%.2f%%)\n", report.Error5xxCount, report.Error5xxRate*100)
	fmt.Printf("Latency P95/99: %dms / %dms\n", report.P95LatencyMs, report.P99LatencyMs)
	fmt.Println("Top IPs:")
	for _, ip := range report.TopIPs {
		fmt.Printf("  - %s (%d requests)\n", ip.IP, ip.Count)
	}
}
