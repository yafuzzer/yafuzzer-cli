package output

import (
	"fmt"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode"
)

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}
func Table(w io.Writer, head []string, rows [][]string, plain bool) error {
	if f, ok := w.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		width, _, _ := term.GetSize(int(f.Fd()))
		if width <= 0 {
			width, _ = strconv.Atoi(os.Getenv("COLUMNS"))
		}
		if width > 0 {
			return ttyTable(w, head, rows, plain, width)
		}
	}
	tw := tabwriter.NewWriter(w, 0, 4, 3, ' ', 0)
	fmt.Fprintln(tw, Heading(w, strings.Join(head, "\t"), plain))
	for _, r := range rows {
		for i, c := range r {
			if i != 0 {
				fmt.Fprint(tw, "\t")
			}
			fmt.Fprint(tw, safe(c))
		}
		fmt.Fprintln(tw)
	}
	return tw.Flush()
}
func Detail(w io.Writer, v any, indent string) {
	switch a := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(a))
		for k := range a {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if _, ok := a[k].(map[string]any); ok {
				fmt.Fprintln(w, indent+safe(k))
				Detail(w, a[k], indent+"  ")
			} else {
				fmt.Fprintf(w, "%s%-18s %s\n", indent, safe(k), safe(fmt.Sprint(a[k])))
			}
		}
	default:
		fmt.Fprintln(w, indent+safe(fmt.Sprint(a)))
	}
}

func ttyTable(w io.Writer, head []string, rows [][]string, plain bool, width int) error {
	widths := make([]int, len(head))
	for i, h := range head {
		widths[i] = runewidth.StringWidth(h)
	}
	for _, r := range rows {
		for i, v := range r {
			if i < len(widths) {
				widths[i] = max(widths[i], runewidth.StringWidth(safe(v)))
			}
		}
	}
	total := 2 * (len(head) - 1)
	for _, n := range widths {
		total += n
	}
	// Prefer a vertical record to dropping identifiers or status.
	if total > width {
		printLine := func(s string) error { _, err := fmt.Fprintln(w, runewidth.Wrap(s, width)); return err }
		if len(rows) == 0 {
			return printLine(strings.Join(head, " "))
		}
		for j, r := range rows {
			if j > 0 {
				if err := printLine(""); err != nil {
					return err
				}
			}
			for i, h := range head {
				if i < len(r) {
					if err := printLine(h + "  " + safe(r[i])); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	line := func(row []string) string {
		var b strings.Builder
		for i, v := range row {
			if i >= len(widths) {
				break
			}
			v = safe(v)
			b.WriteString(v)
			if i < len(widths)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-runewidth.StringWidth(v)+2))
			}
		}
		return b.String()
	}
	if _, err := fmt.Fprintln(w, Heading(w, line(head), plain)); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := fmt.Fprintln(w, line(r)); err != nil {
			return err
		}
	}
	return nil
}
