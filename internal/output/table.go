package output

import (
	"fmt"
	"io"
	"sort"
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
