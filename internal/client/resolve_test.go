package client

import (
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"testing"
)

func TestUnique(t *testing.T) {
	ids := []string{"abcd", "abef"}
	for ref, code := range map[string]int{"a": 6, "abc": 0, "z": 4, "": 2} {
		id, e := unique(ref, ids)
		if errorsx.Code(e) != code || code == 0 && id != "abcd" {
			t.Fatal(ref, id, e)
		}
	}
}
