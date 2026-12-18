package cli

import (
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

func ended(s session, ref string) (record, error) {
	id, e := s.RunID(s.Context, ref)
	if e != nil {
		return nil, e
	}
	var run record
	if e = s.Read(s.Context, client.Path("runs", id), &run); e != nil {
		return nil, e
	}
	if field(run, "id") != id || field(run, "ended_at") == "" {
		return nil, errorsx.New(6, "expected a completed run, stop active runs first")
	}
	return run, nil
}
func (o *options) restart() *cobra.Command {
	var v overrides
	cmd := o.remote("restart RUN", "Create another run from a completed run's state", func(s session, a []string) error {
		r, e := ended(s, a[0])
		if e != nil {
			return e
		}
		body := record{"project": r["project"], "target": r["target"], "state_id": r["state_id"], "limit_seconds": r["limit_seconds"]}
		if _, ok := r["environment_revision"]; ok {
			body["restart_of"] = r["id"]
		}
		return v.send(s, client.Path("runs"), body)
	})
	v.flags(cmd)
	return cmd
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		group(root, "run", "Inspect and manage runs").AddCommand(o.restart())
	})
}
