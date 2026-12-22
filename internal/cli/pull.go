package cli

import (
	"bytes"
	"errors"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func recoveryContext(data []byte) *project.Connection {
	var local struct {
		Context *project.Connection `toml:"context"`
	}
	if _, err := toml.Decode(string(data), &local); err == nil && local.Context != nil && project.ValidName(local.Context.Name) {
		return local.Context
	}
	return nil
}

func sameConfig(name string, original []byte) bool {
	st, e := os.Lstat(name)
	if original == nil {
		return errors.Is(e, os.ErrNotExist)
	}
	if e != nil || !st.Mode().IsRegular() {
		return false
	}
	current, e := os.ReadFile(name)
	return e == nil && bytes.Equal(current, original)
}

// Use a syntax parser so hash characters in strings never become comments.
// Keep notes with their keys, moving orphaned notes to the document end.
func keepComments(old, next []byte) ([]byte, error) {
	if !bytes.Contains(old, []byte("#")) {
		return next, nil
	}
	notes := map[string][]string{}
	var order []string
	var out bytes.Buffer
	scan := func(data []byte, collect bool) error {
		p := unstable.Parser{KeepComments: true}
		p.Reset(data)
		var section string
		var pending []string
		pos := 0
		for p.NextExpression() {
			n := p.Expression()
			var walk func(*unstable.Node)
			walk = func(x *unstable.Node) {
				for ; x != nil; x = x.Next() {
					if x.Kind == unstable.Comment {
						pending = append(pending, string(p.Raw(x.Raw)))
					}
					if x.Child() != nil {
						walk(x.Child())
					}
				}
			}
			if collect {
				walk(n)
			}
			if n.Kind == unstable.Comment {
				continue
			}
			var parts []string
			it := n.Key()
			offset := -1
			for it.Next() {
				node := it.Node()
				if offset < 0 {
					offset = int(node.Raw.Offset)
				}
				parts = append(parts, string(node.Data))
			}
			key := strings.Join(parts, "\x00")
			if n.Kind == unstable.Table {
				section = key
				key = "table:" + key
			} else {
				key = section + "\x00" + key
			}
			if collect {
				if len(pending) > 0 {
					notes[key] = pending
					order = append(order, key)
					pending = nil
				}
			} else if len(notes[key]) > 0 && offset >= 0 {
				start := bytes.LastIndexByte(data[:offset], '\n') + 1
				out.Write(data[pos:start])
				out.WriteString(strings.Join(notes[key], "\n") + "\n")
				pos = start
				delete(notes, key)
			}
		}
		if collect {
			if len(pending) > 0 {
				notes[""] = pending
				order = append(order, "")
			}
		} else {
			out.Write(data[pos:])
		}
		return p.Error()
	}
	if err := scan(old, true); err != nil {
		return nil, err
	}
	if err := scan(next, false); err != nil {
		return nil, err
	}
	for _, k := range order {
		if lines := notes[k]; len(lines) > 0 {
			out.WriteString("\n" + strings.Join(lines, "\n") + "\n")
		}
	}
	if _, err := project.Parse(out.String()); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
