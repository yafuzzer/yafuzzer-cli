package cli

import (
	"bytes"
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"net/url"
	"strings"
	"time"
)

// New daemons expose session status separately from their internal v1 phase.
func sessionStatus(r record) string {
	if s := field(r, "status"); s != "" {
		return s
	}
	return field(r, "phase")
}
func active(r record) bool {
	switch sessionStatus(r) {
	case "completed", "finished", "failed", "cancelled":
		return false
	}
	return field(r, "ended_at") == ""
}
func readRuns(s session, p, t string, max int) ([]record, error) {
	data := []record{}
	for off := 0; ; off += 200 {
		var page []record
		path := fmt.Sprintf("/v1/runs?limit=200&offset=%d&project=%s&target=%s", off, url.QueryEscape(p), url.QueryEscape(t))
		if e := s.Read(s.Context, path, &page); e != nil {
			return nil, e
		}
		for _, r := range page {
			if p != "" && (field(r, "project") != p || field(r, "target") != t) {
				continue
			}
			data = append(data, r)
			if len(data) == max {
				return data, nil
			}
		}
		if len(page) < 200 {
			return data, nil
		}
	}
}
func duration(r record) (string, string) {
	start, e := time.Parse(time.RFC3339Nano, field(r, "started_at"))
	if e != nil {
		return "-", "-"
	}
	end, e := time.Parse(time.RFC3339Nano, field(r, "ended_at"))
	if e != nil {
		end = time.Now()
	}
	d := end.Sub(start).Truncate(time.Second)
	v := d.String()
	if d >= 24*time.Hour {
		v = fmt.Sprintf("%dd %02dh %02dm", d/(24*time.Hour), d/time.Hour%24, d/time.Minute%60)
	}
	return start.Local().Format("2006-01-02 15:04"), v
}
func (f flags) runs(s session, p, t string, a []string) error {
	if len(a) > 0 && a[0] == "start" {
		var out record
		if e := s.Write(s.Context, "POST", client.Path("projects", p, "targets", t, "runs"), record{"reuse_corpus": f.reuse}, &out); e != nil {
			return e
		}
		if out["synthetic"] == true && !s.JSON {
			fmt.Fprintln(s.Writer, "Offline control only. Uploaded sources are not executed.")
		}
		return s.Show(out)
	}
	data, e := readRuns(s, p, t, 0)
	if e != nil {
		return e
	}
	if len(a) == 0 || a[0] == "history" {
		labels := runLabels(data, 8)
		if p == "" && !f.all {
			filtered := []record{}
			for _, r := range data {
				if active(r) {
					filtered = append(filtered, r)
				}
			}
			data = filtered
		}
		names := map[string]string{}
		if len(data) > 0 {
			ps, e := s.Projects(s.Context)
			if e != nil {
				return e
			}
			for _, pr := range ps {
				names[pr.ID] = pr.Name
			}
		}
		i, j := f.bounds(len(data))
		data = data[i:j]
		var rows [][]string
		var ids []string
		for _, r := range data {
			id := field(r, "id")
			ids = append(ids, id)
			start, d := duration(r)
			r["project_id"] = r["project"]
			if name := names[field(r, "project")]; name != "" {
				r["project"] = name
			}
			rev := "-"
			if n := fmt.Sprint(r["revision"]); n != "0" && n != "<nil>" {
				rev = "r" + n
			}
			label := labels[id]
			if s.Full {
				label = id
			}
			rows = append(rows, []string{label, field(r, "project"), field(r, "target"), rev, sessionStatus(r), d, start})
		}
		return s.List([]string{"RUN ID", "PROJECT", "TARGET", "REV", "STATUS", "DURATION", "STARTED"}, rows, ids, data)
	}
	var matches []string
	for _, r := range data {
		id := field(r, "id")
		if len(a) == 1 && active(r) || len(a) == 2 && a[1] != "" && strings.HasPrefix(id, a[1]) {
			matches = append(matches, id)
		}
	}
	if len(matches) == 0 {
		if len(a) == 1 {
			return errorsx.New(6, "no active runs")
		}
		return errorsx.New(4, "run not found")
	}
	if len(matches) > 1 {
		return errorsx.New(6, "specify a unique run ID (%s)", strings.Join(matches, ", "))
	}
	id := matches[0]
	path := client.Path("runs", id)
	switch a[0] {
	case "status":
		return s.detail(path)
	case "report", "export":
		for _, r := range data {
			if field(r, "id") != id {
				continue
			}
			if a[0] == "export" {
				return f.download(s, r, runLabels(data, 8)[id])
			}
			var v record
			if err := s.Read(s.Context, path+"/result", &v); err != nil {
				return err
			}
			return renderReport(s.Writer, s.JSON, v, r, f.projectName)
		}
		return invalid()
	case "stop":
		var out record
		if e = s.Write(s.Context, "POST", path+"/stop", nil, &out); e != nil {
			return e
		}
		return s.Show(out)
	case "rm":
		if e = s.Write(s.Context, "DELETE", path, nil, nil); e != nil {
			return e
		}
		return s.Show(record{"removed": id})
	case "log":
		var prev string
		for {
			var state record
			if f.follow {
				if e = s.Read(s.Context, path, &state); e != nil {
					return e
				}
			}
			var buf bytes.Buffer
			e = s.Read(s.Context, path+"/logs", &buf)
			if e != nil && !(f.follow && active(state) && errorsx.Code(e) == 4) {
				return e
			}
			if f.follow && buf.Len() == 0 && active(state) {
				// Empty snapshots during finalization do not reset the last window.
				buf.WriteString(prev)
			}
			delta := logDelta(prev, buf.String())
			if delta != "" || !f.follow {
				if s.JSON {
					e = s.Show(record{"logs": delta})
				} else {
					_, e = fmt.Fprint(s.Writer, delta)
				}
				if e != nil {
					return e
				}
			}
			if !f.follow || !active(state) {
				return nil
			}
			prev = buf.String()
			select {
			case <-s.Done():
				return s.Err()
			case <-time.After(time.Second):
			}
		}
	}
	return invalid()
}

// Find the longest suffix of the previous window matching a prefix of
// the new window. Accept only line boundaries when the window slides.
// A snapshot alone cannot distinguish identical consecutive windows.
func logDelta(prev, next string) string {
	if prev == "" || next == "" || strings.HasPrefix(next, prev) {
		return strings.TrimPrefix(next, prev)
	}
	fail := make([]int, len(next))
	advance := func(j int, b byte) int {
		for j > 0 && (j == len(next) || next[j] != b) {
			j = fail[j-1]
		}
		if next[j] == b {
			j++
		}
		return j
	}
	for i := 1; i < len(next); i++ {
		fail[i] = advance(fail[i-1], next[i])
	}
	n := 0
	for i := 0; i < len(prev); i++ {
		n = advance(n, prev[i])
	}
	for n > 0 && n < len(prev) && prev[len(prev)-n-1] != '\n' {
		n = fail[n-1]
	}
	return next[n:]
}
