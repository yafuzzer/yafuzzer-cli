package cli

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/output"
)

type session struct {
	context.Context
	*client.Client
	output.Format
	name, endpoint string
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
		p, e := o.resolve(c, s, false, args...)
		if e != nil {
			return errorsx.New(2, "%w", e)
		}
		api, e := client.Open(p.Host, o.timeout)
		if e != nil {
			return errorsx.New(2, "%w", e)
		}
		defer api.Close()
		{
			if _, e = api.ServerVersion(c.Context()); e != nil {
				return e
			}
		}
		return action(session{c.Context(), api, f, p.Name, p.Host}, args)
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
