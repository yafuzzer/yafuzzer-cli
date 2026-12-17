package cli

import (
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"net/url"
	"strconv"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		group(root, "run", "Inspect and manage runs").AddCommand(o.runs())
	})
}
func (o *options) runs() *cobra.Command {
	var all bool
	var project, target, phase string
	var limit, offset int
	ls := o.remote("ls", "List active runs", func(s session, _ []string) error {
		if limit < 1 || limit > 200 || offset < 0 {
			return errorsx.New(2, "expected limit 1-200 and nonnegative offset")
		}
		q := url.Values{"target": {target}, "phase": {phase}}
		if project != "" {
			p, e := s.ProjectID(s.Context, project)
			if e != nil {
				return e
			}
			q.Set("project", p)
		}
		data := []record{}
		active := !all && phase == ""
		skip, start, size := 0, offset, limit
		if active {
			skip, start, size = offset, 0, 200
		}
		for len(data) < limit {
			q.Set("limit", strconv.Itoa(size))
			q.Set("offset", strconv.Itoa(start))
			var page []record
			if e := s.Read(s.Context, "/v1/runs?"+q.Encode(), &page); e != nil {
				return e
			}
			for _, r := range page {
				if active && (field(r, "ended_at") != "" || r["phase"] == "finished" || r["phase"] == "failed") {
					continue
				}
				if skip > 0 {
					skip--
					continue
				}
				data = append(data, r)
				if len(data) == limit {
					break
				}
			}
			if !active || len(page) < size {
				break
			}
			start += size
		}
		var rows [][]string
		var ids []string
		for _, r := range data {
			id := field(r, "id")
			ids = append(ids, id)
			rows = append(rows, []string{s.ID(id), s.ID(field(r, "project")), field(r, "target"), s.ID(field(r, "state_id")), field(r, "phase"), field(r, "runtime")})
		}
		return s.List([]string{"ID", "PROJECT", "TARGET", "STATE", "PHASE", "RUNTIME"}, rows, ids, data)
	})
	f := ls.Flags()
	f.BoolVarP(&all, "all", "a", false, "Include ended runs")
	f.StringVar(&project, "project", "", "Project name or ID")
	f.StringVar(&target, "target", "", "Target name")
	f.StringVar(&phase, "phase", "", "Exact phase (includes ended runs)")
	f.IntVar(&limit, "limit", 50, "Page size (1-200)")
	f.IntVar(&offset, "offset", 0, "Matching records to skip")
	return ls
}
