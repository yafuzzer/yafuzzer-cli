package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

func (o *options) remove() *cobra.Command {
	var yes bool
	var cmd *cobra.Command
	cmd = o.remote("rm RUN", "Delete a terminal run and its files", func(s session, a []string) error {
		r, e := ended(s, a[0])
		if e != nil {
			return e
		}
		id := field(r, "id")
		if !yes {
			in, ok := cmd.InOrStdin().(*os.File)
			if !ok {
				return errorsx.New(2, "non-interactive removal requires --yes")
			}
			info, e := in.Stat()
			if e != nil || info.Mode()&os.ModeCharDevice == 0 {
				return errorsx.New(2, "non-interactive removal requires --yes")
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Permanently remove run %s and its files? [y/N] ", id)
			answer, e := bufio.NewReader(in).ReadString('\n')
			if e != nil || !strings.EqualFold(strings.TrimSpace(answer), "y") {
				return errorsx.New(1, "removal cancelled")
			}
		}
		if e = s.Write(s.Context, "DELETE", client.Path("runs", id), nil, nil); e != nil {
			return e
		}
		if s.JSON {
			return s.Show(record{"id": id, "removed": true})
		}
		_, e = fmt.Fprintln(s.Writer, id)
		return e
	})
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion")
	return cmd
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		group(root, "run", "Inspect and manage runs").AddCommand(o.remove())
	})
}
