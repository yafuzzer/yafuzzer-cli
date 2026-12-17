package cli

import (
	"context"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/output"
	"github.com/yafuzzer/yafuzzer-cli/internal/version"
)

type session struct {
	context.Context
	*client.Client
	output.Format
}
type operation func(session, []string) error

func (o *options) remote(use, help string, action operation) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: help, Args: cobra.NoArgs}
	if use != cmd.Name() {
		cmd.Args = cobra.ExactArgs(1)
	}
	cmd.RunE = func(c *cobra.Command, args []string) error {
		s, f, e := o.settings(c)
		if e != nil {
			return e
		}
		p, e := s.Resolve(o.name, o.host)
		if e != nil {
			return errorsx.New(2, "%w", e)
		}
		api, e := client.Open(p.Host, o.timeout)
		if e != nil {
			return errorsx.New(2, "%w", e)
		}
		defer api.Close()
		if use != "version" && use != "health" {
			if _, e = api.ServerVersion(c.Context()); e != nil {
				return e
			}
		}
		return action(session{c.Context(), api, f}, args)
	}
	return cmd
}

type record = map[string]any

func field(row record, key string) string {
	if v, ok := row[key].(string); ok {
		return v
	}
	return ""
}
func (s session) detail(path string) error {
	var data record
	if e := s.Read(s.Context, path, &data); e != nil {
		return e
	}
	return s.Show(data)
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		var offline bool
		v := o.remote("version", "Show client and server versions", func(s session, _ []string) error {
			data := record{"client": version.Info()}
			var err error
			if !offline {
				var server map[string]string
				server, err = s.ServerVersion(s.Context)
				if server != nil {
					data["server"] = server
				}
			}
			if e := s.Show(data); e != nil {
				return e
			}
			return err
		})
		v.Flags().BoolVar(&offline, "client", false, "Skip the server query")
		root.AddCommand(v, o.remote("info", "Show server resources", func(s session, _ []string) error { return s.detail("/v1/system") }),
			o.remote("health", "Check liveness and readiness", func(s session, _ []string) error {
				data := record{}
				for _, p := range []string{"healthz", "readyz"} {
					var status record
					if e := s.Read(s.Context, "/"+p, &status); e != nil {
						return fmt.Errorf("%s: %w", p, e)
					}
					data[p] = status
				}
				return s.Show(data)
			}))
	})
}
