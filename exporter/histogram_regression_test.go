package exporter

import (
	dto "github.com/prometheus/client_model/go"
	"testing"
)

func TestLatencyHistogramTotalsIncludeOverflow(t *testing.T) {
	for _, tc := range []struct {
		name      string
		buckets   []Bucket
		last      Bucket
		wantCount uint64
		wantSum   float64
	}{
		{"overflow_above_largest_bucket", []Bucket{{100, 50, 1}}, Bucket{100, 20000, 2}, 3, 20050},
		{"explicit_bucket_above_largest_bound", []Bucket{{100, 50, 1}, {7000, 6500, 1}}, Bucket{7000, 9000, 1}, 3, 15550},
		{"ordinary", []Bucket{{100, 50, 1}}, Bucket{100, 150, 1}, 2, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := NewExporter("localhost:6379", "test")
			if err != nil {
				t.Fatal(err)
			}
			e.addLatencyMetrics(tc.buckets, tc.last, false, "command")
			var metric dto.Metric
			if err := e.latencyMetrics[0].Write(&metric); err != nil {
				t.Fatal(err)
			}
			h := metric.GetHistogram()
			t.Logf("count=%d sum=%v", h.GetSampleCount(), h.GetSampleSum())
			if h.GetSampleCount() != tc.wantCount || h.GetSampleSum() != tc.wantSum {
				t.Errorf("got count=%d sum=%v, want %d %v", h.GetSampleCount(), h.GetSampleSum(), tc.wantCount, tc.wantSum)
			}
		})
	}
}
