package cli

import (
	"fmt"
	"github.com/google/shlex"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
	"golang.org/x/term"
	"os"
	"os/exec"
	"strings"
)

func editMessage(p project.Plan) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", errorsx.New(2, "non-interactive apply requires -m")
	}
	f, e := os.CreateTemp("", "yaf-message-*")
	if e != nil {
		return "", e
	}
	defer os.Remove(f.Name())
	fmt.Fprintf(f, "\n# %s r%d -> r%d\n", p.Project, p.Revision, p.Revision+1)
	for _, v := range p.Changes {
		fmt.Fprintln(f, "#", v.Status, v.Target)
	}
	for _, v := range p.Removed {
		fmt.Fprintln(f, "# removed", v)
	}
	if e = f.Close(); e != nil {
		return "", e
	}
	editor := "vi"
	for _, key := range []string{"YAF_EDITOR", "VISUAL", "EDITOR"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			editor = v
			break
		}
	}
	args, e := editorArgs(editor)
	if e != nil {
		return "", e
	}
	cmd := exec.Command(args[0], append(args[1:], f.Name())...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if e = cmd.Run(); e != nil {
		return "", e
	}
	data, e := os.ReadFile(f.Name())
	var lines []string
	for _, l := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n"), e
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		var dry bool
		var message string
		var cmd *cobra.Command
		cmd = o.remote("apply", "Publish a project revision", func(s session, a []string) error {
			p, e := plan(s, a)
			if e != nil {
				return e
			}
			if !dry && p.Changed {
				if !cmd.Flags().Changed("message") {
					message, e = editMessage(p)
					if e != nil {
						return e
					}
				}
				p.Message = strings.TrimSpace(message)
				if p.Message == "" {
					return errorsx.New(2, "empty revision message")
				}
				if e = p.Apply(s.Context, s.Client); e != nil {
					return e
				}
			}
			return summary(s, p.Summary)
		})
		cmd.Flags().BoolVar(&dry, "dry-run", false, "Preview changes")
		cmd.Flags().StringVarP(&message, "message", "m", "", "Revision message")
		root.AddCommand(cmd)
	})
}

func editorArgs(s string) ([]string, error) {
	args, err := shlex.Split(s)
	if err != nil || len(args) == 0 || args[0] == "" {
		return nil, errorsx.New(2, "invalid editor command, check quoting")
	}
	return args, nil
}
