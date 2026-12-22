package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestExportPaths(t *testing.T) {
	for _, key := range []string{"../secret", "logs/../../etc", "/root", "artifacts/./data", "corpus/\\test", "logs/a\nx"} {
		if safeExportPath(key) {
			t.Fatal(key)
		}
	}
	if !safeExportPath("artifacts/a/b") {
		t.Fatal("valid path")
	}
}
func TestReportSummary(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		var v record
		d := json.NewDecoder(strings.NewReader(`{"status":"complete","report":{"ended_at":"2026-01-03T00:00:00Z","progress":{"last_at":"2026-01-01T00:00:00Z","metrics":{"coverage":{"initial":5,"final":9}}},"statistics":{"active_time_ns":2000000000,"metrics":{"executions":50,"execs_per_second":7}}}}`))
		d.UseNumber()
		if e := d.Decode(&v); e != nil {
			t.Fatal(e)
		}
		var b bytes.Buffer
		if e := renderReport(&b, asJSON, v, record{"id": "abc"}, "sample"); e != nil {
			t.Fatal(e)
		}
		want := []string{"Avg. speed", "25.00 exec/s", "2d 00h 00m", "+4"}
		if asJSON {
			want = []string{`"average_execs_per_second":25`}
		}
		for _, s := range want {
			if !strings.Contains(b.String(), s) {
				t.Fatal(b.String())
			}
		}
	}
}
