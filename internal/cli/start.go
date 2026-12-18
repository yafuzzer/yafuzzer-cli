package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

type overrides struct {
	limit string
	reuse bool
}

func (v *overrides) flags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&v.limit, "limit", "", "Override duration for this run only (0 disables)")
	cmd.Flags().BoolVar(&v.reuse, "reuse-corpus", false, "Request compatible corpus from the latest completed run")
}
func (v overrides) send(s session, path string, body record) error {
	if v.limit != "" {
		seconds, e := project.Seconds(v.limit)
		if e != nil {
			return errorsx.New(2, "%w", e)
		}
		body["limit_seconds"] = seconds
	}
	body["reuse_corpus"] = v.reuse
	return mutate(s, path, body)
}
func mutate(s session, path string, body any) error {
	var result record
	if e := s.Write(s.Context, "POST", path, body, &result); e != nil {
		return e
	}
	if s.Quiet {
		_, e := fmt.Fprintln(s.Writer, field(result, "id"))
		return e
	}
	return s.Show(result)
}
func (o *options) start() *cobra.Command {
	var v overrides
	cmd := o.remote("start TARGET", "Start the server's applied state without uploading", func(s session, a []string) error {
		l, e := project.Load()
		if e != nil {
			return errorsx.New(2, "%w", e)
		}
		if _, ok := l.Targets[a[0]]; !ok {
			return errorsx.New(2, "unknown local target %q", a[0])
		}
		caps, e := s.Capabilities(s.Context)
		if e != nil {
			return e
		}
		if l.Version == 2 {
			if e = caps.RequireEnvironment(); e != nil {
				return e
			}
		}
		p, e := s.Lookup(s.Context, l.Project.Name)
		if e != nil {
			return e
		}
		if p.ID == "" {
			return errorsx.New(4, "project missing, run yaf apply first")
		}
		return v.send(s, client.Path("projects", p.ID, "targets", a[0], "runs"), record{})
	})
	v.flags(cmd)
	return cmd
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		group(root, "run", "Inspect and manage runs").AddCommand(o.start())
	})
}
