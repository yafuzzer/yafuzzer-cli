package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Build a real main package: go test binaries do not always have VCS stamps.
func TestBuildMetadata(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	dir := t.TempDir()
	bin := filepath.Join(t.TempDir(), "probe")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	run := func(name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const mod = "github.com/yafuzzer/yafuzzer-cli"
	const pkg = mod + "/internal/version"
	write("go.mod", "module "+mod+"\n\ngo 1.22\n")
	if err := os.MkdirAll(filepath.Join(dir, "internal/version"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"internal/version/version.go", "PKGBUILD"} {
		data, err := os.ReadFile(filepath.Join("..", file))
		if err != nil {
			t.Fatal(err)
		}
		write(file, string(data))
	}
	write("main.go", `package main
import ("fmt"; "github.com/yafuzzer/yafuzzer-cli/internal/version")
func main() {
	m := version.Info()
	fmt.Println(len(m), m["version"], m["commit"], m["platform"])
}`)
	check := func(label, version, commit string, flags ...string) {
		t.Helper()
		run("go", append([]string{"build", "-o", bin}, flags...)...)
		want := "3 " + version + " " + commit + " " + runtime.GOOS + "/" + runtime.GOARCH
		if got := run(bin); got != want {
			t.Fatalf("%s: got %q, want %q", label, got, want)
		}
		t.Log(label, want)
	}
	packaged := func(want string) {
		t.Helper()
		if got := run("bash", "-c", "source ./PKGBUILD; _yaf_commit"); got != want {
			t.Fatalf("PKGBUILD: got %q, want %q", got, want)
		}
	}
	check("source archive", "dev", "unknown", "-buildvcs=false")
	packaged("unknown")
	run("git", "init", "-q")
	run("git", "add", ".")
	run("git", "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--no-gpg-sign", "-qm", "initial")
	hash := run("git", "rev-parse", "HEAD")
	check("clean", "dev", hash)
	packaged(hash)
	write("extra.go", "package main\n")
	check("dirty", "dev", hash+"-dirty")
	packaged(hash + "-dirty")
	check("release", "0.5.0", "explicit", "-ldflags", "-X "+pkg+".Version=0.5.0 -X "+pkg+".Commit=explicit")
	check("version only", "0.5.0", hash+"-dirty", "-ldflags", "-X "+pkg+".Version=0.5.0")
}
