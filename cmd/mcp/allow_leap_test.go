package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func noop(*cobra.Command, []string) {}

func TestCursorAllowLeapAddsEveryCommandButUninstallAndReinstall(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	path := filepath.Join(dir, ".cursor", "cli-config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	mine := "{\n  \"permissions\": {\n    \"allow\": [\"Shell(ls)\"],\n    \"deny\": []\n  },\n  \"version\": 1\n}\n"
	if err := os.WriteFile(path, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	root := &cobra.Command{Use: "leap"}
	server := &cobra.Command{Use: "server"}
	for _, n := range []string{"info", "uninstall", "reinstall"} {
		server.AddCommand(&cobra.Command{Use: n, Run: noop})
	}
	root.AddCommand(&cobra.Command{Use: "push", Run: noop}, server)

	allowLeapInCursor(ui{w: &bytes.Buffer{}}, true, cursorLeapRules(root))
	first, _ := os.ReadFile(path)
	var c struct {
		Permissions struct{ Allow, Deny []string }
		Version     int
	}
	if err := json.Unmarshal(first, &c); err != nil {
		t.Fatalf("%v\n%s", err, first)
	}
	if want := []string{"Shell(ls)", "Shell(leap push)", "Shell(leap server info)"}; !reflect.DeepEqual(c.Permissions.Allow, want) || c.Version != 1 {
		t.Fatalf("allow = %v, want %v\n%s", c.Permissions.Allow, want, first)
	}

	allowLeapInCursor(ui{w: &bytes.Buffer{}}, true, cursorLeapRules(root))
	if again, _ := os.ReadFile(path); !bytes.Equal(again, first) {
		t.Fatalf("a second run changed the file:\n%s", again)
	}
}
