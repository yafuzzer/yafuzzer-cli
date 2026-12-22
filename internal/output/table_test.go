package output

import (
	"github.com/mattn/go-runewidth"
	"strings"
	"testing"
)

func TestTerminalWidth(t *testing.T) {
	for _, width := range []int{35, 120} {
		var b strings.Builder
		if e := ttyTable(&b, []string{"RUN ID", "PROJECT", "STATUS"}, [][]string{{"aabbccdd", strings.Repeat("長", 30), "running"}}, true, width); e != nil {
			t.Fatal(e)
		}
		for _, line := range strings.Split(b.String(), "\n") {
			if runewidth.StringWidth(line) > width {
				t.Fatal(line)
			}
		}
		if !strings.Contains(b.String(), "aabbccdd") || !strings.Contains(b.String(), "running") {
			t.Fatal(b.String())
		}
	}
}
