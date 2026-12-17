package cli

import (
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		g := group(root, "project", "Inspect projects")
		g.AddCommand(o.remote("ls", "List projects", func(s session, _ []string) error {
			var data []record
			if e := s.Read(s.Context, "/v1/projects", &data); e != nil {
				return e
			}
			var rows [][]string
			var ids []string
			for _, p := range data {
				id := field(p, "id")
				ids = append(ids, id)
				rows = append(rows, []string{s.ID(id), field(p, "name"), field(p, "profile"), field(p, "description")})
			}
			return s.List([]string{"ID", "NAME", "PROFILE", "DESCRIPTION"}, rows, ids, data)
		}), o.remote("inspect PROJECT", "Read project metadata by name or ID", func(s session, a []string) error {
			id, e := s.ProjectID(s.Context, a[0])
			if e != nil {
				return e
			}
			return s.detail(client.Path("projects", id))
		}))
	})
}
