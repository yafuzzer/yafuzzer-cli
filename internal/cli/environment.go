package cli

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func describeProfile(l client.Lock) string {
	text := l.Profile.Language + " " + l.Profile.Version
	var names []string
	for name, v := range l.Packages {
		names = append(names, name+"="+v)
	}
	sort.Strings(names)
	if len(names) != 0 {
		text += " (" + strings.Join(names, ", ") + ")"
	}
	return text
}

func environmentSummary(s session, p *project.EnvironmentPlan) error {
	if s.JSON {
		return s.Show(p)
	}
	if s.Quiet {
		_, err := fmt.Fprintln(s.Writer, p.Next.Digest)
		return err
	}
	before := "legacy control"
	manifests := map[string]string{}
	revision := p.Current.Revision
	if p.Changed {
		revision++
	}
	if old := p.Current.Lock; old != nil {
		before = describeProfile(*old)
		manifests = old.Input.Manifests
	}
	next := p.Next.Lock
	data := record{"previous": before, "previous_revision": p.Current.Revision, "next_revision": revision, "resolved": describeProfile(next),
		"revision_change": p.Changed, "full_apply": p.Full, "lock_update": p.Update, "cached": p.Next.Cached,
		"cpu": p.Resources.CPU, "memory_mib": p.Resources.Memory, "control_image": next.Image, "watchdog": next.Watchdog, "digest": p.Next.Digest}
	var files []string
	for name, d := range next.Input.Manifests {
		if manifests[name] != d {
			files = append(files, name)
		}
	}
	for name := range manifests {
		if _, ok := next.Input.Manifests[name]; !ok {
			files = append(files, name+" (removed)")
		}
	}
	if len(files) > 0 {
		sort.Strings(files)
		data["changed_manifests"] = strings.Join(files, ", ")
	}
	if p.Current.Revision > 0 && p.Resources != p.Current.Resources {
		data["previous_cpu"] = p.Current.Resources.CPU
		data["previous_memory_mib"] = p.Current.Resources.Memory
	}
	if p.RequestedMemory != "" {
		data["requested_memory"] = p.RequestedMemory
	}
	return s.Show(data)
}

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		g := group(root, "env", "Inspect and resolve the shared project environment")
		for _, action := range []string{"profiles", "inspect", "history", "validate", "diff", "update"} {
			cmd := o.remote(action, map[string]string{
				"profiles": "List trusted server profiles", "inspect": "Inspect the active or a historical revision", "history": "List published revisions",
				"validate": "Check compatibility on the server", "diff": "Preview the shared environment", "update": "Refresh yafuzzer.lock without publishing",
			}[action], func(s session, args []string) error {
				caps, err := s.Capabilities(s.Context)
				if err != nil {
					return err
				}
				if err = caps.RequireEnvironment(); err != nil {
					return err
				}
				if action == "profiles" {
					return s.detail(client.Path("environment-profiles"))
				}
				l, err := project.Load()
				if err != nil {
					return err
				}
				remote, err := s.Lookup(s.Context, l.Project.Name)
				if err != nil {
					return err
				}
				if action == "inspect" || action == "history" {
					if remote.ID == "" {
						return fmt.Errorf("project has not been applied")
					}
					base := client.Path("projects", remote.ID, "environment")
					if action == "inspect" {
						if len(args) > 0 {
							n, e := strconv.ParseInt(args[0], 10, 64)
							if e != nil || n < 1 {
								return fmt.Errorf("expected a positive revision number")
							}
							base += "/history/" + strconv.FormatInt(n, 10)
						}
						return s.detail(base)
					}
					var list []record
					if err = s.Read(s.Context, base+"/history", &list); err != nil {
						return err
					}
					var rows [][]string
					var ids []string
					for _, v := range list {
						id := fmt.Sprint(v["revision"])
						ids = append(ids, id)
						rows = append(rows, []string{id, s.ID(field(v, "digest")), field(v, "created_at")})
					}
					return s.List([]string{"REVISION", "DIGEST", "CREATED"}, rows, ids, list)
				}
				if l.Version != 2 {
					return fmt.Errorf("use version = 2 to manage the project environment")
				}
				plan, e := l.Resolve(s.Context, s.Client, remote.ID, action == "update")
				if e != nil {
					return e
				}
				if action == "validate" && plan.Update {
					return fmt.Errorf("locked versions unavailable, run yaf env update")
				}
				if action == "update" {
					if e = l.UpdateLock(plan.Next.Lock); e != nil {
						return e
					}
					plan.Update = false
				}
				return environmentSummary(s, plan)
			})
			if action == "inspect" {
				cmd.Use = "inspect [REVISION]"
				cmd.Args = cobra.MaximumNArgs(1)
			}
			g.AddCommand(cmd)
		}
	})
}
