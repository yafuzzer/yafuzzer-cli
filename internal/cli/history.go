package cli

import (
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"net/url"
	"strconv"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		for _, kind := range []string{"target", "state"} {
			var project, target string
			var limit, offset int
			ls := o.remote("ls", "List "+kind+" records within a project", func(s session, _ []string) error {
				id, e := s.ProjectID(s.Context, project)
				if e != nil {
					return e
				}
				path := client.Path("projects", id, kind+"s")
				var rows [][]string
				if kind == "target" {
					var names []string
					if e = s.Read(s.Context, path, &names); e != nil {
						return e
					}
					for _, n := range names {
						rows = append(rows, []string{n})
					}
					return s.List([]string{"TARGET"}, rows, names, names)
				}
				q := url.Values{"target": {target}, "limit": {strconv.Itoa(limit)}, "offset": {strconv.Itoa(offset)}}
				var states []record
				if e = s.Read(s.Context, path+"?"+q.Encode(), &states); e != nil {
					return e
				}
				var ids []string
				for _, st := range states {
					key := field(st, "state_id")
					ids = append(ids, key)
					rows = append(rows, []string{s.ID(key), field(st, "target")})
				}
				return s.List([]string{"STATE", "TARGET"}, rows, ids, states)
			})
			ls.Flags().StringVar(&project, "project", "", "Project name or ID")
			_ = ls.MarkFlagRequired("project")
			if kind == "state" {
				ls.Flags().StringVar(&target, "target", "", "Target name")
				ls.Flags().IntVar(&limit, "limit", 50, "Page size (1-200)")
				ls.Flags().IntVar(&offset, "offset", 0, "Records to skip")
			}
			group(root, kind, "Inspect project "+kind+"s").AddCommand(ls)
		}
	})
}
