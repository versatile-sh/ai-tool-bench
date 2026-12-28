//go:build session

package mapdoor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestASessionWithoutDockerAsksTheRealMap(t *testing.T) {
	unit, file, project, script := os.Getenv("MAPDOOR_UNIT"), os.Getenv("MAPDOOR_TOOL"),
		os.Getenv("MAPDOOR_PROJECT"), os.Getenv("MAPDOOR_SESSION")
	tool, err := ReadTool(file)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	socket := filepath.Join(folder, "map.sock")
	d := &Door{Tool: tool, Unit: unit, User: fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		Project: project, Inside: "/work", Map: t.TempDir()}
	if err := d.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	}()
	l, err := Listen(t.Context(), socket)
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() { served <- d.Serve(t.Context(), l) }()
	out, err := exec.CommandContext(t.Context(), "sh", script, socket).CombinedOutput()
	t.Logf("%s", out)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-served; err != nil {
		t.Fatal(err)
	}
}
