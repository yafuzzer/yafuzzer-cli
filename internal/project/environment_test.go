package project

import (
	"os"
	"strings"
	"testing"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

const projectText = `
[project]
name="test"
sources=["src"]
[targets.a]
[targets.b]
`

func localEnvironment(t *testing.T, extra string) Local {
	t.Helper()
	cfg, e := Parse("version=2\n" + projectText + extra)
	if e != nil {
		t.Fatal(e)
	}
	l := Local{cfg, t.TempDir()}
	if e = os.Mkdir(l.Root+"/src", 0700); e != nil {
		t.Fatal(e)
	}
	writeInput(t, l, "src/data", "inert")
	return l
}
func writeInput(t *testing.T, l Local, name, data string) {
	t.Helper()
	if e := os.WriteFile(l.Root+"/"+name, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
}

func TestDetectProject(t *testing.T) {
	l := localEnvironment(t, `
[environment]
language="auto"
[environment.dependencies]
system=["pkg-config","make"]
[resources]
cpu=1
memory="2GiB"
`)
	r, err := l.Limits()
	if err != nil || r.CPU != 1 || r.Memory != 32 {
		t.Fatal(r, err)
	}
	in, err := l.Detect()
	if err != nil || in.Language != "control" || in.System[0] != "make" {
		t.Fatal(in, err)
	}
	writeInput(t, l, "go.mod", "module example.test/demo\ngo 1.22\n")
	writeInput(t, l, "src/go.mod", "module example.test/sub\ngo 1.23\n")
	in, err = l.Detect()
	if err != nil || in.Language != "go" || in.Version != "1.23" || len(in.Manifests) != 2 {
		t.Fatal(in, err)
	}
	l.Environment.Version = "1.22"
	if _, err = l.Detect(); err == nil {
		t.Fatal("ignored module minimum")
	}
	l.Environment.Version = ""
	writeInput(t, l, "src/source.cpp", "")
	if _, err = l.Detect(); err == nil {
		t.Fatal("ambiguous detection")
	}
	l.Environment.Language = "c++"
	in, err = l.Detect()
	if err != nil || in.Language != "cpp" {
		t.Fatal(in, err)
	}
}
func TestInvalidEnvironment(t *testing.T) {
	for _, extra := range []string{
		"[environment]\nimage='custom'", "[targets.a.environment]\nlanguage='go'", "[[environments]]\nlanguage='go'",
	} {
		if _, e := Parse("version=2\n" + projectText + extra); e == nil {
			t.Fatal(extra)
		}
	}
	if _, e := Parse("version=1\n" + projectText + "[environment]\nlanguage='go'"); e == nil {
		t.Fatal("mixed versions")
	}
	for _, extra := range []string{
		"[resources]\ncpu=0", "[resources]\nmemory='0GiB'", "[environment]\nengine='external'",
		"[environment.dependencies]\nsystem=['gcc','gcc']", "[environment.dependencies]\nsystem=['a b']",
	} {
		if _, e := localEnvironment(t, extra).Detect(); e == nil {
			t.Fatal(extra)
		}
	}
	l := localEnvironment(t, "")
	for _, text := range []string{"go 1.23\n", "not a module", strings.Repeat("x", 1<<20+1)} {
		writeInput(t, l, "go.mod", text)
		if _, e := l.Detect(); e == nil {
			t.Fatal("invalid module")
		}
	}
	if e := os.Symlink("src/data", l.Root+"/CMakeLists.txt"); e != nil {
		t.Fatal(e)
	}
	writeInput(t, l, "go.mod", "module example.test/demo\n")
	if _, e := l.Detect(); e == nil {
		t.Fatal("followed symlink")
	}
}
func TestLocalLock(t *testing.T) {
	l := localEnvironment(t, "")
	lock := client.Lock{Format: 1, Image: "test", Profile: client.EnvironmentProfile{Language: "go"}}
	if err := l.UpdateLock(lock); err != nil {
		t.Fatal(err)
	}
	loaded, err := l.readLock()
	if err != nil || loaded.Image != lock.Image {
		t.Fatal(loaded, err)
	}
	writeInput(t, l, Lockfile, "{}")
	if _, err = l.readLock(); err == nil {
		t.Fatal("bad lock accepted")
	}
	if err = os.Remove(l.Root + "/" + Lockfile); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink("src/data", l.Root+"/"+Lockfile); err != nil {
		t.Fatal(err)
	}
	if err = l.UpdateLock(lock); err == nil {
		t.Fatal("lock symlink accepted")
	}
}

func TestDebianRequirements(t *testing.T) {
	l := localEnvironment(t, "[environment.dependencies]\napt=['make=4.4.1-2','libc6']\nrepositories=[]")
	in, err := l.Detect()
	if err != nil || in.Repositories == nil || len(*in.Repositories) != 0 || in.Apt[0] != "libc6" {
		t.Fatal(in, err)
	}
	for _, bad := range []string{"apt=['make','make=1']", "apt=['make=']", "apt=['make=1=2']", "repositories=['debian','debian']", "apt=['make']\nsystem=['git']"} {
		if _, err := localEnvironment(t, "[environment.dependencies]\n"+bad).Detect(); err == nil {
			t.Fatal(bad)
		}
	}
	l = localEnvironment(t, "")
	for _, text := range []string{`{"version":42,"format":1,"profile":{"language":"control"},"image":"x"}`, `{"format":1,"image":"x","profile":{"language":"go"},"unknown":true}`} {
		writeInput(t, l, Lockfile, text)
		if _, err := l.readLock(); err == nil {
			t.Fatal(text)
		}
	}
}
