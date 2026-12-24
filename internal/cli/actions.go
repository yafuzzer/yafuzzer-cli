package cli

import (
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"io"
	"strconv"
	"time"
)

func validActionNumber(s string) bool {
	n, err := strconv.ParseInt(s, 10, 64)
	return err == nil && n > 0 && fmt.Sprint(n) == s
}

func actionProgress(out io.Writer, kind, name string, quiet bool) func(int64, string) {
	if quiet {
		return nil
	}
	announced := false
	return func(n int64, status string) {
		if !announced {
			fmt.Fprintf(out, "%s #%d · yaf project %s log %d\n", kind, n, name, n)
			announced = true
		}
		fmt.Fprintf(out, "%s #%d %s\n", kind, n, status)
	}
}

func (f flags) actionLog(s session, path string, a []string) error {
	if f.follow {
		return invalid()
	}
	if len(a) == 2 {
		if !validActionNumber(a[1]) {
			return invalid()
		}
		var rec record
		if err := s.Read(s.Context, path+"/"+a[1]+"/log", &rec); err != nil {
			return err
		}
		if s.JSON {
			return s.Show(rec)
		}
		_, e := fmt.Fprintln(s.Writer, client.ActionText(field(rec, "log")))
		return e
	}
	rows := [][]string{}
	ids := []string{}
	list := []record{}
	for off := f.offset; ; off += 200 {
		var page []record
		if err := s.Read(s.Context, fmt.Sprintf("%s?limit=200&offset=%d", path, off), &page); err != nil {
			return err
		}
		for _, r := range page {
			id := fmt.Sprint(r["id"])
			rev := "-"
			if r["revision"] != nil {
				rev = "r" + fmt.Sprint(r["revision"])
			}
			start, d := duration(r)
			if t, e := time.Parse(time.RFC3339Nano, field(r, "started_at")); e == nil {
				start = t.Local().Format("2006-01-02 15:04")
			}
			rows = append(rows, []string{id, field(r, "action"), rev, field(r, "status"), d, start})
			ids = append(ids, id)
			list = append(list, r)
			if len(list) == f.limit {
				break
			}
		}
		if len(page) < 200 || len(list) == f.limit {
			break
		}
	}
	return s.List([]string{"ID", "ACTION", "REV", "STATUS", "DURATION", "STARTED"}, rows, ids, list)
}
