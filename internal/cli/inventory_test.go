package cli

import (
	"context"
	"github.com/bovinphang/jumpserver-agent-cli/internal/daemon"
	"github.com/bovinphang/jumpserver-agent-cli/internal/remote"
	"io"
	"path/filepath"
	"testing"
)

func inventoryRunner(t *testing.T) func(int, ...string) daemon.Result {
	path := filepath.Join(t.TempDir(), "config.yaml")
	return func(exit int, args ...string) daemon.Result {
		t.Helper()
		a := &app{path: path, ctx: context.Background(), err: io.Discard, nonInteractive: true, json: true}
		r, _ := a.execute(args)
		if r.Exit() != exit {
			t.Fatalf("%v: %+v", args, r)
		}
		return r
	}
}
func TestInventoryCLI(t *testing.T) {
	run := inventoryRunner(t)
	for _, id := range []string{"a", "b"} {
		run(0, "asset", "add", id, "--name", "db", "--address", "10.0.0.1", "--account", "user", "--tags", "prod,linux")
	}
	run(5, "asset", "get", "db")
	run(5, "asset", "remove", "db")
	run(0, "asset", "edit", "a", "--address", "10.0.0.2")
	run(2, "asset", "edit", "a", "--auth", "invalid")
	r := run(0, "asset", "search", "PROD")
	rows := r.Data.([]remote.Asset)
	if len(rows) != 2 || rows[0].Address != "10.0.0.2" || rows[0].Auth != "agent" || rows[0].Name != "db" {
		t.Fatal(rows)
	}
	p := filepath.Join(t.TempDir(), "assets.yaml")
	run(0, "asset", "export", p)
	run(2, "asset", "import", p)
	run(0, "asset", "remove", "b")
	run(0, "asset", "remove", "a")
	run(0, "asset", "import", p)
	again := run(0, "asset", "get", "b").Data.(remote.Asset)
	if again.Binding == "" || again.Binding == rows[1].Binding {
		t.Fatal("重新导入不得继承旧权限")
	}
}
func TestInventoryNonInteractive(t *testing.T) {
	run := inventoryRunner(t)
	run(2, "init")
	run(2, "init", "--ssh", "ssh user@host; echo bad")
	run(2, "init", "--gateway", "host", "--url", "http://example.org")
	run(4, "auth", "login")
	run(4, "task", "verify", "task")
	run(4, "auth", "logout")
}
