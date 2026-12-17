package errorsx

import (
	"context"
	"os"
	"testing"
)

func TestCodes(t *testing.T) {
	if Code(context.Canceled) != 130 || Code(os.ErrPermission) != 5 || Code(New(3, "failed")) != 3 || Code(nil) != 0 {
		t.Fatal("invalid exit mapping")
	}
}
