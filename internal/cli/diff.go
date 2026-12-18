package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func plan(s session, args []string) (project.Plan, error) {
	l, e := project.Load()
	if e != nil {
		return project.Plan{}, errorsx.New(2, "%w", e)
	}
	name := ""
	if len(args) > 0 {
		name = args[0]
		if name == "" {
			return project.Plan{}, errorsx.New(2, "empty target")
		}
	}
	names, e := l.Names(name)
	if e != nil {
		return project.Plan{}, errorsx.New(2, "%w", e)
	}
	p, e := l.Plan(s.Context, s.Client, names)
	if p.Environment != nil && name != "" {
		p.Environment.Partial = true
	}
	return p, e
}
func summary(s session, p project.Summary) error {
	if s.JSON {
		return s.Show(p)
	}
	var rows [][]string
	var ids []string
	for _, v := range p.Changes {
		rows = append(rows, []string{v.Target, v.Status, s.ID(v.State), strconv.Itoa(v.Limit), strconv.Itoa(v.Files), strconv.FormatInt(v.Upload, 10)})
		ids = append(ids, v.State)
	}
	if !s.Quiet {
		fmt.Fprintf(s.Writer, "Project %s\n", p.Project)
		if p.Environment != nil {
			if err := environmentSummary(s, p.Environment); err != nil {
				return err
			}
		}
	}
	if e := s.List([]string{"TARGET", "STATUS", "STATE", "LIMIT (s)", "FILES", "UPLOAD (B)"}, rows, ids, p); e != nil || s.Quiet {
		return e
	}
	label := "Preview"
	if p.Applied {
		label = "Applied"
	}
	_, e := fmt.Fprintf(s.Writer, "%s  %d files (%d bytes), %d unique objects, %d present, %d to transfer (%d bytes)\n", label, p.Files, p.Bytes, p.Unique, p.Present, p.Missing, p.Upload)
	return e
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		cmd := o.remote("diff [TARGET]", "Preview target changes and missing bytes", func(s session, a []string) error {
			p, e := plan(s, a)
			if e != nil {
				return e
			}
			return summary(s, p.Summary)
		})
		cmd.Args = cobra.MaximumNArgs(1)
		root.AddCommand(cmd)
	})
}
