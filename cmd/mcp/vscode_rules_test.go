package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/tensorleap/leap-cli/pkg/analytics"
	"github.com/tensorleap/leap-cli/pkg/config"
)

func runVSCodeConfig(t *testing.T, dir string, args ...string) (string, map[string]interface{}) {
	t.Helper()
	t.Setenv("HOME", dir)
	viper.Reset()
	t.Cleanup(viper.Reset)
	if err := config.InitConfig(filepath.Join(dir, "config.yaml")); err != nil {
		t.Fatal(err)
	}
	var props map[string]interface{}
	t.Cleanup(func() { sendEvent = func(analytics.EventType, map[string]interface{}) {} })
	sendEvent = func(_ analytics.EventType, p map[string]interface{}) { props = p }
	var out bytes.Buffer
	cmd := newConfigCmd()
	cmd.SetOut(&out)
	cmd.SetArgs(append([]string{"vscode", "--no-skills"}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out.String())
	}
	return out.String(), props
}

func vscodeRulesIn(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]map[string]any
	if err := json.Unmarshal(b, &settings); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	return settings[vscodeAutoApproveSetting]
}

func TestVSCodeRulesAreNotWrittenWithoutATerminalOrTheFlag(t *testing.T) {
	dir := t.TempDir()
	out, props := runVSCodeConfig(t, dir)
	if _, err := os.Stat(vscodeSettingsPaths()[0]); !os.IsNotExist(err) {
		t.Fatalf("settings.json written without asking: %v", err)
	}
	if !strings.Contains(out, "leap mcp config vscode --vscode-allow-leap") || props["vscode_allow_leap"] != false {
		t.Errorf("props %v\n%s", props, out)
	}
}

func TestVSCodeAllowLeapAddsItsRulesAndKeepsTheUsersSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	path := vscodeSettingsPaths()[0]
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	mine := "{\n    \"editor.fontSize\": 13,\n    \"chat.tools.terminal.autoApprove\": {\n        \"git status\": true,\n        \"leap\": true\n    }\n}\n"
	if err := os.WriteFile(path, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}

	out, props := runVSCodeConfig(t, dir, "--vscode-allow-leap")
	want := "{\n    \"editor.fontSize\": 13,\n    \"chat.tools.terminal.autoApprove\": {\n        \"git status\": true,\n        \"leap\": true,\n        \"leap server uninstall\": false,\n        \"leap server reinstall\": false\n    }\n}\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Fatalf("settings.json:\n%s", got)
	}
	if !strings.Contains(out, "Enable Auto Approve...") || props["vscode_allow_leap"] != true {
		t.Errorf("props %v\n%s", props, out)
	}

	out, props = runVSCodeConfig(t, dir)
	if !strings.Contains(out, "already has leap") || props["vscode_allow_leap"] != true {
		t.Errorf("second run: props %v\n%s", props, out)
	}
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Fatalf("second run changed settings.json:\n%s", got)
	}
}

func TestVSCodeSettingsWithCommentsAreLeftAlone(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	path := vscodeSettingsPaths()[0]
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	mine := "{\n  // my font\n  \"editor.fontSize\": 13,\n}\n"
	if err := os.WriteFile(path, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	out, props := runVSCodeConfig(t, dir, "--vscode-allow-leap")
	if got, _ := os.ReadFile(path); string(got) != mine {
		t.Fatalf("settings.json changed:\n%s", got)
	}
	if !strings.Contains(out, `"chat.tools.terminal.autoApprove": {"leap": true, "leap server uninstall": false, "leap server reinstall": false}`) || props["vscode_allow_leap"] != false {
		t.Errorf("props %v\n%s", props, out)
	}
}

func TestVSCodeAllowLeapAlsoCoversWindowsConnectedToThisMachine(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	desktop := vscodeSettingsPaths()[0]
	machine := filepath.Join(dir, ".vscode-server", "data", "Machine", "settings.json")
	if err := os.MkdirAll(filepath.Join(dir, ".vscode-server", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := vscodeSettingsPaths(); len(got) != 1 || got[0] != machine {
		t.Fatalf("server only: %v", got)
	}
	if err := os.MkdirAll(filepath.Dir(desktop), 0o755); err != nil {
		t.Fatal(err)
	}
	runVSCodeConfig(t, dir, "--vscode-allow-leap")
	for _, p := range []string{desktop, machine} {
		if rules := vscodeRulesIn(t, p); rules["leap"] != true || rules["leap server uninstall"] != false {
			t.Errorf("%s: %v", p, rules)
		}
	}
}
