package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
	"sort"
	"strconv"
	"strings"
)

type flags struct {
	exportOptions

	verbose                                               bool
	acceptRebuild                                         bool
	limit, offset                                         int
	all, yes, reuse, follow, dry, ours, theirs, overwrite bool
	message                                               string
}

func (f *flags) page(c *cobra.Command) {
	c.Flags().IntVar(&f.limit, "limit", 0, "Maximum records (0 for all)")
	c.Flags().IntVar(&f.offset, "offset", 0, "Skip matching records")
	c.Flags().BoolVarP(&f.all, "all", "a", false, "Include historical entries")
}
func (f flags) bounds(n int) (int, int) {
	start := min(n, f.offset)
	if f.limit > 0 && f.limit < n-start {
		n = start + f.limit
	}
	return start, n
}
func invalid() error { return errorsx.New(2, "invalid arguments") }
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		for _, name := range []string{"project", "projects", "ps"} {
			var f flags
			c := o.remote(name, "List "+name, func(s session, a []string) error {
				if name == "ps" {
					return f.runs(s, "", "", nil)
				}
				if len(a) == 0 || a[0] == "ls" {
					if len(a) > 1 {
						return invalid()
					}
					ps, e := s.Projects(s.Context)
					if e != nil {
						return e
					}
					start, end := f.bounds(len(ps))
					ps = ps[start:end]
					var ids []string
					var rows [][]string
					data := []record{}
					for _, p := range ps {
						rows = append(rows, []string{s.ID(p.ID), p.Name, p.Description})
						ids = append(ids, p.ID)
						data = append(data, record{"id": p.ID, "name": p.Name, "description": p.Description})
					}
					return s.List([]string{"ID", "NAME", "DESCRIPTION"}, rows, ids, data)
				}
				p, e := s.Lookup(s.Context, a[0])
				if e != nil {
					return e
				}
				if p.ID == "" {
					return errorsx.New(4, "project %q not found", a[0])
				}
				return f.dispatch(s, p, a[1:])
			})
			f.page(c)
			if name == "project" {
				c.Use = "project [NAME] [ACTION]"
				c.Aliases = []string{"p"}
				c.Short = "Manage projects and targets"
				c.Long = "project ls | NAME status [rN] | history | log [NUMBER] | cancel NUMBER | diff rN [rN] | restore rN | pull | rm | targets | target ls | target NAME ACTION\nTarget actions: status [ID], history, start, stop [ID], report ID, export ID, log ID, rm ID"
				c.Example = "  yaf p demo t parser history\n  yaf project demo diff r2 r5"
				c.Args = cobra.ArbitraryArgs
				f.bindExport(c)
				c.Flags().BoolVarP(&f.verbose, "verbose", "v", false, "Stream restore output")
				c.Flags().BoolVar(&f.acceptRebuild, "accept-rebuild", false, "Accept changed artifact checksums on restore")
				c.Flags().BoolVarP(&f.yes, "yes", "y", false, "Confirm deletion or overwrite")
				c.Flags().BoolVar(&f.reuse, "reuse-corpus", false, "Reuse compatible corpus")
				c.Flags().BoolVarP(&f.follow, "follow", "f", false, "Follow log")
				c.Flags().BoolVar(&f.dry, "dry-run", false, "Preview pull")
				c.Flags().BoolVar(&f.ours, "ours", false, "Prefer local values")
				c.Flags().BoolVar(&f.theirs, "theirs", false, "Prefer server values")
				c.Flags().BoolVar(&f.overwrite, "overwrite", false, "Replace local configuration")
				c.MarkFlagsMutuallyExclusive("ours", "theirs", "overwrite")
				c.Flags().StringVarP(&f.message, "message", "m", "", "Restore message")
				c.ValidArgsFunction = o.complete
			}
			execute := c.RunE
			c.RunE = func(c *cobra.Command, a []string) error {
				if f.limit < 0 || f.offset < 0 {
					return invalid()
				}
				if name == "project" {
					if len(a) == 0 || len(a) == 1 && a[0] != "ls" || len(a) >= 2 && len(a) < 4 && (a[1] == "t" || a[1] == "target") && (len(a) == 2 || a[2] != "ls") {
						return c.Help()
					}
					if e := validateAction(c, a); e != nil {
						return e
					}
					if len(a) > 1 && !f.yes && (a[1] == "rm" || a[1] == "restore" || (f.overwrite && !f.dry) || len(a) == 5 && a[3] == "rm") {
						word := ""
						if a[1] == "rm" {
							word = a[0]
						}
						if e := confirm(c, strings.Join(a, " ")+"?", word); e != nil {
							return e
						}
					}
				}
				return execute(c, a)
			}
			root.AddCommand(c)
		}
	})
}

func validateAction(c *cobra.Command, a []string) error {
	for _, opt := range []string{"output", "corpus", "artifacts", "logs", "report"} {
		if c.Flags().Changed(opt) && (len(a) != 5 || a[3] != "export") {
			return invalid()
		}
	}
	if len(a) == 1 && a[0] == "ls" {
		return nil
	}
	if len(a) < 2 || !project.ValidName(a[0]) || a[0] == "ls" {
		return invalid()
	}
	action := a[1]
	n := len(a) - 2
	choices := map[string][2]int{"status": {0, 1}, "history": {}, "log": {0, 1}, "cancel": {1, 1}, "diff": {1, 2}, "restore": {1, 1}, "pull": {}, "rm": {}, "targets": {}}
	if action == "target" || action == "t" {
		if len(a) == 3 && a[2] == "ls" {
			action = "targets"
			n = 0
		} else {
			if len(a) < 4 || a[2] == "ls" || !project.ValidName(a[2]) {
				return invalid()
			}
			action = a[3]
			n = len(a) - 4
			choices = map[string][2]int{"status": {0, 1}, "history": {}, "start": {}, "stop": {0, 1}, "report": {1, 1}, "export": {1, 1}, "log": {1, 1}, "rm": {1, 1}}
		}
	}
	bounds, ok := choices[action]
	if !ok || n < bounds[0] || n > bounds[1] {
		return invalid()
	}
	if action == "cancel" && !validActionNumber(a[2]) {
		return invalid()
	}
	for opt, want := range map[string]string{"dry-run": "pull", "ours": "pull", "theirs": "pull", "overwrite": "pull", "follow": "log", "reuse-corpus": "start", "message": "restore", "accept-rebuild": "restore", "verbose": "restore"} {
		if c.Flags().Changed(opt) && action != want {
			return invalid()
		}
	}
	return nil
}
func (f flags) dispatch(s session, p client.Project, a []string) error {
	path := client.Path("projects", p.ID)
	switch a[0] {
	case "rm":
		if e := s.Write(s.Context, "DELETE", path, nil, nil); e != nil {
			return e
		}
		return s.Show(record{"removed": p.Name})
	case "target", "t", "targets":
		sel, e := s.Selections(s.Context, p.ID)
		if e != nil {
			return e
		}
		if len(a) <= 2 {
			names := []string{}
			for k, v := range sel {
				if f.all || v.Revision > 0 {
					names = append(names, k)
				}
			}
			sort.Strings(names)
			i, j := f.bounds(len(names))
			names = names[i:j]
			var rows [][]string
			for _, n := range names {
				state := "active"
				if sel[n].Revision == 0 {
					state = "inactive"
				}
				rows = append(rows, []string{n, state})
			}
			return s.List([]string{"NAME", "STATE"}, rows, names, names)
		}
		v, ok := sel[a[1]]
		if !ok {
			return errorsx.New(4, "target %q not found", a[1])
		}
		if a[2] == "status" && len(a) == 3 {
			runs, e := readRuns(s, p.ID, a[1], 5)
			if e != nil {
				return e
			}
			return s.Show(record{"target": a[1], "applied": v.Revision > 0, "state_id": v.State, "limit_seconds": v.Limit, "recent_runs": runs})
		}
		f.projectName = p.Name
		return f.runs(s, p.ID, a[1], a[2:])
	case "cancel":
		var result record
		if err := s.Write(s.Context, "POST", path+"/actions/"+a[1]+"/cancel", nil, &result); err != nil {
			return err
		}
		if field(result, "status") != "cancelled" {
			return errorsx.New(6, "action %s was not cancelled (status %s), see yaf project %s log %s", a[1], field(result, "status"), p.Name, a[1])
		}
		if s.Quiet && !s.JSON {
			return nil
		}
		return s.Show(result)
	case "log":
		return f.actionLog(s, path+"/actions", a)
	case "history":
		rows := [][]string{}
		ids := []string{}
		list := []record{}
		for off := f.offset; ; off += 200 {
			var page []record
			if e := s.Read(s.Context, fmt.Sprintf("%s/revisions?limit=200&offset=%d", path, off), &page); e != nil {
				return e
			}
			for _, r := range page {
				id := "r" + fmt.Sprint(r["number"])
				rows = append(rows, []string{id, field(r, "created"), field(r, "message")})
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
		return s.List([]string{"REV", "CREATED", "MESSAGE"}, rows, ids, list)
	}
	return f.revision(s, p, a)
}
func revisionNumber(ref string) (int64, error) {
	n, e := strconv.ParseInt(strings.TrimPrefix(ref, "r"), 10, 64)
	if e != nil || n < 1 || ref != fmt.Sprintf("r%d", n) {
		return 0, invalid()
	}
	return n, nil
}
