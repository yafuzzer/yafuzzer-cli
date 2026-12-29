package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
	"unicode"
)

func number(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	x, e := n.Float64()
	return x, e == nil
}
func compact(n float64) string {
	for _, unit := range []struct {
		scale float64
		name  string
	}{{1e9, "B"}, {1e6, "M"}, {1e3, "k"}} {
		if n >= unit.scale {
			return fmt.Sprintf("%.2f%s", n/unit.scale, unit.name)
		}
	}
	return fmt.Sprintf("%g", n)
}
func elapsed(v any) string {
	n, _ := v.(json.Number)
	ns, e := n.Int64()
	if e != nil {
		return "—"
	}
	d := time.Duration(ns)
	if d >= 24*time.Hour {
		return fmt.Sprintf("%dd %02dh %02dm", d/(24*time.Hour), d/time.Hour%24, d/time.Minute%60)
	}
	return d.Round(time.Millisecond).String()
}
func renderReport(w io.Writer, asJSON bool, v, r record, name string) error {
	report, _ := v["report"].(record)
	stats, _ := report["statistics"].(record)
	metrics, _ := stats["metrics"].(record)
	executions, ok := number(metrics["executions"])
	active, known := number(stats["active_time_ns"])
	speed := "—"
	if report != nil {
		v["session"] = record{"id": r["id"], "project": name, "project_id": r["project"], "target": r["target"], "revision": r["revision"], "environment_revision": r["environment_revision"], "resources": r["resources"], "state_id": r["state_id"]}
		if metrics != nil {
			delete(metrics, "execs_per_second")
			metrics["average_execs_per_second"] = nil
			if ok && known && active > 0 {
				avg := executions * 1e9 / active
				metrics["average_execs_per_second"] = avg
				speed = compactAverage(avg) + " exec/s"
			}
		}
	}
	if asJSON {
		return json.NewEncoder(w).Encode(v)
	}
	var out strings.Builder
	line := func(label string, value any) {
		if value != nil {
			fmt.Fprintf(&out, "  %-15s %v\n", label, value)
		}
	}
	line("Session", r["id"])
	line("Project", name)
	line("Target", r["target"])
	if rev, ok := number(r["revision"]); ok && rev > 0 {
		line("Revision", fmt.Sprintf("r%.0f", rev))
	}
	if status := sessionStatus(r); status != "" {
		line("Session status", status)
	}
	if reason := field(r, "reason"); reason != "" {
		line("Session reason", reason)
	}
	line("Report", v["status"])
	if report != nil {
		if report["synthetic"] == true {
			line("Profile", "offline control (synthetic metrics)")
		}
		line("Engine", report["engine"])
		line("Outcome", report["outcome"])
		line("Reason", report["reason"])
		out.WriteString("\nTime\n")
		line("Started", report["started_at"])
		line("Finished", report["ended_at"])
		line("Duration", elapsed(stats["elapsed_time_ns"]))
		line("Active", elapsed(stats["active_time_ns"]))
		out.WriteString("\nExecution\n")
		if ok {
			line("Executions", compact(executions))
			line("Avg. speed", speed)
		}
		line("Restarts", stats["restarts"])
		line("Errors", stats["target_errors"])
		renderProgress(&out, report, metrics, line)
		if count := report["artifact_count"]; count != nil {
			out.WriteString("\nArtifacts\n")
			line("Total", count)
		}
	}
	_, err := io.WriteString(w, strings.Map(func(c rune) rune {
		if unicode.IsControl(c) && c != '\n' {
			return ' '
		}
		return c
	}, out.String()))
	return err
}
func compactAverage(n float64) string {
	if n >= 1000 {
		return compact(n)
	}
	return fmt.Sprintf("%.2f", n)
}
func sizeText(n float64) string {
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB"} {
		if n < 1024 || unit == "TiB" {
			return fmt.Sprintf("%.4g %s", n, unit)
		}
		n /= 1024
	}
	return "—"
}

func renderProgress(out *strings.Builder, report, metrics record, line func(string, any)) {
	progress, _ := report["progress"].(record)
	values, _ := progress["metrics"].(record)
	if values == nil {
		values = record{}
		for key, label := range map[string]string{"libfuzzer.coverage": "coverage", "libfuzzer.features": "features", "corpus_entries": "corpus", "corpus_bytes": "corpus_bytes"} {
			if v, ok := metrics[key]; ok {
				values[label] = record{"final": v}
			}
		}
	}
	if len(values) > 0 || progress["last_at"] != nil {
		out.WriteString("\nProgress\n")
	}
	if last, e := time.Parse(time.RFC3339Nano, field(progress, "last_at")); e == nil {
		line("Last change", last.UTC().Format(time.RFC3339))
		if end, e := time.Parse(time.RFC3339Nano, field(report, "ended_at")); e == nil && !end.Before(last) {
			line("Unchanged", elapsed(json.Number(fmt.Sprint(end.Sub(last).Nanoseconds()))))
		}
	}
	keys := make([]string, 0, len(values))
	hasInitial := false
	for name, raw := range values {
		v, _ := raw.(record)
		if _, ok := number(v["final"]); ok {
			keys = append(keys, name)
			hasInitial = hasInitial || v["initial"] != nil
		}
	}
	sort.Strings(keys)
	if hasInitial {
		fmt.Fprintf(out, "  %-15s %12s %12s %12s\n", "", "INITIAL", "FINAL", "DELTA")
	}
	for _, key := range keys {
		v, _ := values[key].(record)
		final, _ := number(v["final"])
		label := map[string]string{"coverage": "Coverage", "features": "Features", "corpus": "Corpus", "corpus_bytes": "Corpus size"}[key]
		if label == "" {
			label = key
		}
		display := compact
		if key == "corpus_bytes" {
			display = sizeText
		}
		if !hasInitial {
			line(label, display(final))
			continue
		}
		a, d := "—", "—"
		if initial, ok := number(v["initial"]); ok {
			a = display(initial)
			delta := final - initial
			if delta < 0 {
				d = "-" + display(-delta)
			} else {
				d = "+" + display(delta)
			}
		}
		fmt.Fprintf(out, "  %-15s %12s %12s %12s\n", label, a, display(final), d)
	}
	if avg, ok := number(progress["average_rss_bytes"]); ok {
		out.WriteString("\nResources\n")
		line("Avg. RSS", sizeText(avg))
		if peak, ok := number(progress["peak_rss_bytes"]); ok {
			line("Peak RSS", sizeText(peak))
		}
	} else if rss, ok := number(metrics["rss_bytes"]); ok {
		out.WriteString("\nResources\n")
		line("RSS", sizeText(rss))
	}
}
