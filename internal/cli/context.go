package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/contexts"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/output"
	"sort"
)

func init() { commands = append(commands, addContexts) }
func group(root *cobra.Command, name, help string) *cobra.Command {
	for _, g := range root.Commands() {
		if g.Name() == name {
			return g
		}
	}
	g := &cobra.Command{Use: name, Short: help}
	root.AddCommand(g)
	return g
}
func (o *options) settings(cmd *cobra.Command) (contexts.Store, output.Format, error) {
	s, e := contexts.Load()
	if e != nil {
		return s, output.Format{}, errorsx.New(2, "%w", e)
	}
	style := o.format
	if style == "" {
		style = s.Settings.Output
	}
	if style != "json" && style != "table" || style == "json" && o.quiet || o.timeout <= 0 {
		return s, output.Format{}, errorsx.New(2, "use table or json, quiet only with table, and a positive timeout")
	}
	return s, output.Format{Writer: cmd.OutOrStdout(), JSON: style == "json", Quiet: o.quiet, Full: o.full, Plain: o.plain || s.Settings.Color == "never"}, nil
}
func (o *options) edit(action, help string) *cobra.Command {
	var desc string
	cmd := &cobra.Command{Use: action + " NAME", Short: help, Args: cobra.ExactArgs(1), RunE: func(c *cobra.Command, a []string) error {
		_, f, e := o.settings(c)
		if e != nil {
			return e
		}
		p := contexts.Profile{Name: a[0], Host: o.host, Description: desc}
		if e = contexts.Save(action, p, c.Flags().Changed("description")); e != nil {
			return errorsx.New(2, "%w", e)
		}
		if f.JSON {
			return f.Show(map[string]string{"name": p.Name})
		}
		_, e = fmt.Fprintln(f.Writer, p.Name)
		return e
	}}
	if action == "create" || action == "update" {
		cmd.Flags().StringVar(&desc, "description", "", "Connection description")
	}
	return cmd
}
func addContexts(root *cobra.Command, o *options) {
	g := group(root, "context", "Manage local connections")
	g.AddCommand(o.edit("create", "Save a connection using --host"),
		&cobra.Command{Use: "inspect [NAME]", Short: "Show connection details", Args: cobra.MaximumNArgs(1), RunE: func(c *cobra.Command, a []string) error {
			s, f, e := o.settings(c)
			if e != nil {
				return e
			}
			name := o.name
			if len(a) > 0 {
				name = a[0]
			}
			p, e := s.Resolve(name, o.host)
			if e != nil {
				return errorsx.New(2, "%w", e)
			}
			return f.Show(map[string]any{"name": p.Name, "description": p.Description, "host": p.Host})
		}},
		&cobra.Command{Use: "ls", Aliases: []string{"list"}, Short: "List connections", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
			s, f, e := o.settings(c)
			if e != nil {
				return e
			}
			current, e := s.Resolve(o.name, o.host)
			if e != nil {
				return errorsx.New(2, "%w", e)
			}
			var names []string
			for n := range s.Profiles {
				names = append(names, n)
			}
			sort.Strings(names)
			var rows [][]string
			var data []map[string]any
			for _, n := range names {
				p := s.Profiles[n]
				label := n
				if n == current.Name {
					label += " *"
				}
				rows = append(rows, []string{label, p.Host, p.Description})
				data = append(data, map[string]any{"name": n, "host": p.Host, "description": p.Description, "current": n == current.Name})
			}
			return f.List([]string{"NAME", "HOST", "DESCRIPTION"}, rows, names, data)
		}})
}
