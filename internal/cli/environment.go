package cli

import (
	"fmt"
	"sort"

	"strings"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func describeProfile(l client.Lock) string {
	text := l.Profile.Language + " " + l.Profile.Version
	if l.Version == 3 {
		text = fmt.Sprintf("Debian %s base %s (%s)", l.Profile.Version, l.BaseVersion, l.Architecture)
	}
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
