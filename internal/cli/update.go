package cli

import (
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		var base, packages, dry bool
		cmd := o.remote("update", "Resolve dependencies and update only the local yafuzzer.lock", func(s session, _ []string) error {
			l, err := project.Load()
			if err != nil {
				return errorsx.New(2, "%w", err)
			}
			p, err := l.Update(s.Context, s.Client, base, packages, dry)
			if err != nil {
				return err
			}
			if s.JSON {
				return s.Show(record{"previous": p.Previous, "next": p.Next.Lock, "digest": p.Next.Digest, "dry_run": dry})
			}
			if s.Quiet {
				return s.Show(p.Next.Digest)
			}
			before := "(none)"
			if p.Previous != nil {
				before = describeProfile(*p.Previous)
			}
			return s.Show(record{"previous": before, "resolved": describeProfile(p.Next.Lock), "control_image": p.Next.Lock.Image, "digest": p.Next.Digest, "dry_run": dry})
		})
		cmd.Flags().BoolVar(&base, "base", false, "Keep package versions unchanged")
		cmd.Flags().BoolVar(&packages, "packages", false, "Keep the control base unchanged")
		cmd.MarkFlagsMutuallyExclusive("base", "packages")
		cmd.Flags().BoolVar(&dry, "dry-run", false, "Preview without writing the lock")
		root.AddCommand(cmd)
	})
}
