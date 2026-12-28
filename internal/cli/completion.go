package cli

import (
	"context"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"sort"
	"strings"
	"time"
)

func (o *options) complete(c *cobra.Command, a []string, prefix string) (out []string, d cobra.ShellCompDirective) {
	d = cobra.ShellCompDirectiveNoFileComp
	add := func(values ...string) {
		for _, v := range values {
			if strings.HasPrefix(v, prefix) {
				out = append(out, v)
			}
		}
	}
	switch len(a) {
	case 0:
		add("ls")
	case 1:
		if a[0] != "ls" {
			add("status", "history", "log", "cancel", "diff", "restore", "pull", "rm", "target", "targets")
		}
		return
	case 2:
		if a[1] == "target" || a[1] == "t" {
			add("ls")
		} else if a[1] != "status" && a[1] != "restore" && a[1] != "diff" && a[1] != "log" && a[1] != "cancel" {
			return
		}
	case 3:
		if a[1] == "target" || a[1] == "t" {
			if a[2] != "ls" {
				add("status", "history", "start", "stop", "report", "export", "log", "rm")
			}
			return
		}
		if a[1] != "diff" {
			return
		}
	case 4:
		if a[1] != "t" && a[1] != "target" || a[3] == "start" || a[3] == "history" {
			return
		}
	default:
		return
	}
	ctx, cancel := context.WithTimeout(c.Context(), 500*time.Millisecond)
	defer cancel()
	st, format, e := o.settings(c)
	if e != nil {
		return
	}
	p, e := o.resolve(c, st, true)
	if e != nil {
		return
	}
	api, e := client.Open(p.Host, 500*time.Millisecond)
	if e != nil {
		return
	}
	defer api.Close()
	ps, e := api.Projects(ctx)
	if e != nil {
		return
	}
	id := ""
	for _, v := range ps {
		if len(a) == 0 {
			add(v.Name)
		} else if a[0] == v.Name {
			id = v.ID
		}
	}
	if id == "" {
		return
	}
	if a[1] != "t" && a[1] != "target" {
		if a[1] == "log" || a[1] == "cancel" {
			var list []record
			if api.Read(ctx, client.Path("projects", id, "actions")+"?limit=200", &list) == nil {
				for _, item := range list {
					if a[1] == "log" || item["status"] == "queued" || item["status"] == "running" {
						add(fmt.Sprint(item["id"]))
					}
				}
			}
			return
		}
		var revs []record
		if api.Read(ctx, client.Path("projects", id, "revisions")+"?limit=200", &revs) == nil {
			for _, v := range revs {
				add("r" + fmt.Sprint(v["number"]))
			}
		}
		return
	}
	if len(a) == 2 {
		items, e := api.Selections(ctx, id)
		if e == nil {
			for name, v := range items {
				if v.Revision > 0 {
					add(name)
				}
			}
		}
		return
	}
	list, e := readRuns(session{ctx, api, format, "", ""}, id, a[2], 0)
	if e != nil {
		return
	}
	labels := runLabels(list, len(prefix))
	for _, r := range list {
		if a[3] == "export" && !exportable(r) {
			continue
		}
		if a[3] == "stop" && !active(r) || (a[3] == "rm" || a[3] == "report") && active(r) {
			continue
		}
		id := field(r, "id")
		if strings.HasPrefix(id, prefix) {
			add(labels[id])
		}
	}
	return
}

// Compare neighbours before filtering so a hidden run cannot make an ID ambiguous.
func runLabels(list []record, minLen int) map[string]string {
	ids := make([]string, len(list))
	for i, r := range list {
		ids[i] = field(r, "id")
	}
	sort.Strings(ids)
	labels := make(map[string]string, len(ids))
	for i, id := range ids {
		n := min(len(id), max(8, minLen))
		for _, j := range []int{i - 1, i + 1} {
			if j < 0 || j >= len(ids) || ids[j] == id {
				continue
			}
			for n < len(id) && strings.HasPrefix(ids[j], id[:n]) {
				n++
			}
		}
		labels[id] = id[:n]
	}
	return labels
}
