package cli

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/contexts"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/output"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
	"golang.org/x/term"
	"os"
	"sort"
	"strings"
)

func (o *options) settings(cmd *cobra.Command) (contexts.Store, output.Format, error) {
	s, e := contexts.Load()
	if e != nil {
		return s, output.Format{}, errorsx.New(2, "%w", e)
	}
	style := o.format
	if style == "" {
		style = s.Settings.Output
	}
	if style != "json" && style != "table" || style == "json" && o.quiet || o.timeout <= 0 || o.color != "auto" && o.color != "always" && o.color != "never" {
		return s, output.Format{}, errorsx.New(2, "invalid format, color or timeout")
	}
	_, off := os.LookupEnv("NO_COLOR")
	return s, output.Format{Writer: cmd.OutOrStdout(), JSON: style == "json", Quiet: o.quiet, Full: o.full, Plain: off || style == "json" || o.color == "never" || o.color == "auto" && (s.Settings.Color == "never" || !output.Terminal(cmd.OutOrStdout()))}, nil
}

func confirm(c *cobra.Command, question, word string) error {
	in, ok := c.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(int(in.Fd())) {
		return errorsx.New(2, "confirmation required in non-interactive mode")
	}
	prompt := "[y/N]"
	if word != "" {
		prompt = "type " + word + " to confirm:"
	} else {
		word = "y"
	}
	fmt.Fprint(c.ErrOrStderr(), question, " ", prompt, " ")
	line, e := bufio.NewReader(in).ReadString('\n')
	if e != nil || strings.TrimSpace(line) != word {
		return errorsx.New(1, "cancelled")
	}
	return nil
}
func localContext() (*project.Connection, error) {
	l, e := project.Load()
	if errors.Is(e, project.ErrMissing) {
		return nil, nil
	}
	return l.Context, e
}
func (o *options) resolve(c *cobra.Command, s contexts.Store, silent bool, args ...string) (contexts.Profile, error) {
	name := s.Settings.Current
	v, e := localContext()
	if e != nil {
		var bad *project.InvalidConfig
		list := c.Name() == "projects" || (c.Name() == "project" && len(args) == 1 && args[0] == "ls")
		overwrite, _ := c.Flags().GetBool("overwrite")
		recover := c.Name() == "project" && len(args) == 2 && args[1] == "pull" && overwrite
		if silent || !errors.As(e, &bad) || (!list && !recover) {
			return contexts.Profile{}, e
		}
		v = recoveryContext(bad.Data)
		if v == nil {
			fmt.Fprintf(c.ErrOrStderr(), "yaf: warning: invalid TOML, using user context %q for recovery\n", name)
		}
	}
	if v != nil {
		name = v.Name
		if name != s.Settings.Current && !silent {
			fmt.Fprintf(c.ErrOrStderr(), "yaf: warning: project context %q overrides %q\n", name, s.Settings.Current)
		}
		if p, exists := s.Profiles[name]; exists {
			if v.Endpoint != "" && p.Host != v.Endpoint {
				return p, fmt.Errorf("conflicting endpoint for %q", name)
			}
		} else if !silent && c.Name() == "apply" && v.Endpoint != "" {
			dry, _ := c.Flags().GetBool("dry-run")
			if dry {
				return contexts.Profile{}, fmt.Errorf("register context %q before preview", name)
			}
			p := contexts.Profile{Name: name, Host: v.Endpoint}
			if e = confirm(c, fmt.Sprintf("Register %q at %q?", name, v.Endpoint), ""); e != nil {
				return p, e
			}
			return p, contexts.Save("create", p, false)
		}
	}
	return s.Resolve(name, "")
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		var page flags
		g := &cobra.Command{Use: "context", Short: "List local connections", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
			s, f, e := o.settings(c)
			if e != nil {
				return e
			}
			v, e := localContext()
			if e != nil {
				var bad *project.InvalidConfig
				if !errors.As(e, &bad) {
					return e
				}
				v = recoveryContext(bad.Data)
				fmt.Fprintln(c.ErrOrStderr(), "yaf: warning: invalid TOML, showing user contexts")
			}
			effective := s.Settings.Current
			if v != nil {
				effective = v.Name
			}
			var names []string
			for n := range s.Profiles {
				names = append(names, n)
			}
			sort.Strings(names)
			if page.limit < 0 || page.offset < 0 {
				return errorsx.New(2, "invalid pagination")
			}
			start, end := page.bounds(len(names))
			names = names[start:end]
			var rows [][]string
			data := []record{}
			for _, n := range names {
				p := s.Profiles[n]
				label := n
				if n == s.Settings.Current {
					label = "* " + n
				} else if n == effective {
					label = "> " + n
				}
				rows = append(rows, []string{label, p.Host, p.Description})
				data = append(data, record{"name": n, "endpoint": p.Host, "current": n == s.Settings.Current, "effective": n == effective})
			}
			return f.List([]string{"NAME", "ENDPOINT", "DESCRIPTION"}, rows, names, data)
		}}
		g.Flags().IntVar(&page.limit, "limit", 0, "Maximum records (0 for all)")
		g.Flags().IntVar(&page.offset, "offset", 0, "Skip matching records")
		root.AddCommand(g)
		for _, verb := range []string{"create", "checkout", "rm"} {
			var yes bool
			cmd := &cobra.Command{Use: verb + " NAME", Short: verb + " a connection", Args: cobra.ExactArgs(1), RunE: func(c *cobra.Command, a []string) error {
				_, f, e := o.settings(c)
				if e != nil {
					return e
				}
				p := contexts.Profile{Name: a[0]}
				action := verb
				if verb == "create" {
					if !project.ValidName(p.Name) {
						return errorsx.New(2, "invalid name")
					}
					p.Host = a[1]
				}
				if verb == "checkout" {
					action = "use"
				}
				if verb == "rm" && !yes {
					if e = confirm(c, "Remove context "+p.Name+"?", ""); e != nil {
						return e
					}
				}
				if e = contexts.Save(action, p, false); e != nil {
					return errorsx.New(2, "%w", e)
				}
				if v, _ := localContext(); v != nil && (verb == "checkout" && v.Name != p.Name || verb == "rm" && v.Name == p.Name) {
					fmt.Fprintf(c.ErrOrStderr(), "yaf: warning: project selects %q\n", v.Name)
				}
				if f.JSON {
					return f.Show(record{"name": p.Name})
				}
				_, e = fmt.Fprintln(f.Writer, p.Name)
				return e
			}}
			if verb == "create" {
				cmd.Use += " ENDPOINT"
				cmd.Args = cobra.ExactArgs(2)
			} else {
				cmd.ValidArgsFunction = func(c *cobra.Command, a []string, p string) ([]string, cobra.ShellCompDirective) {
					var names []string
					s, _ := contexts.Load()
					if len(a) == 0 {
						for n := range s.Profiles {
							if strings.HasPrefix(n, p) {
								names = append(names, n)
							}
						}
					}
					return names, cobra.ShellCompDirectiveNoFileComp
				}
			}
			if verb == "rm" {
				cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
			}
			g.AddCommand(cmd)
		}
		g.AddCommand(o.remote("status", "Check server readiness and versions", func(s session, _ []string) error {
			data := record{"context": s.name, "endpoint": s.endpoint}
			for _, p := range []string{"/v1/version", "/v1/system", "/healthz", "/readyz"} {
				var v record
				if e := s.Read(s.Context, p, &v); e != nil {
					data["unavailable"] = p
					if err := s.Show(data); err != nil {
						return err
					}
					return e
				}
				data[p] = v
			}
			return s.Show(data)
		}))
	})
}
