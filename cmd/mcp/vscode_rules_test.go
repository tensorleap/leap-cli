package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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
	rules := vscodeRules()
	scripts, _ := json.Marshal(rules[3].command)
	notify, _ := json.Marshal(rules[4].command)
	want := "{\n    \"editor.fontSize\": 13,\n    \"chat.tools.terminal.autoApprove\": {\n        \"git status\": true,\n        \"leap\": true,\n        \"leap server uninstall\": false,\n        \"leap server reinstall\": false,\n        " + string(scripts) + ": true,\n        " + string(notify) + ": false\n    }\n}\n"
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
	if !strings.Contains(out, `"chat.tools.terminal.autoApprove": {"leap": true, "leap server uninstall": false, "leap server reinstall": false, "/^`) || props["vscode_allow_leap"] != false {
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

func vscodeDecision(t *testing.T, command string) string {
	t.Helper()
	decision := "asks"
	for _, r := range vscodeRules() {
		if !strings.HasPrefix(r.command, "/") {
			continue
		}
		re, err := regexp.Compile(strings.TrimSuffix(strings.TrimPrefix(r.command, "/"), "/"))
		if err != nil {
			t.Fatal(err)
		}
		if !re.MatchString(command) {
			continue
		}
		if !r.approve {
			return "denied"
		}
		decision = "approved"
	}
	return decision
}

func TestVSCodeSkillScriptRuleCoversTheSkillsScriptsOnly(t *testing.T) {
	t.Setenv("HOME", "/home/ubuntu")
	for command, want := range map[string]string{
		"bash ~/.copilot/skills/tensorleap-analysis/scripts/compat_check.sh 0":                                                               "approved",
		"python3 ~/.copilot/skills/tensorleap-analysis/scripts/tl_api.py digest tensorleap-analysis/v1":                                      "approved",
		"python3 /home/ubuntu/.copilot/skills/tensorleap-integration-creation/scripts/skill_run.py tensorleap-integration-creation finished": "approved",
		"~/.copilot/skills/tensorleap-integration-creation/scripts/run_integration.sh --python ~/.venvs/cifar10_resnet/bin/python":           "approved",
		"~/.venvs/cifar10_resnet/bin/python $HOME/.copilot/skills/tensorleap-integration-creation/scripts/tl_check.py":                       "approved",
		"bash ~/.copilot/skills/tensorleap-integration-creation/scripts/notify_finish.sh acme detection none omri":                           "denied",
		`python3 -c "import os" ~/.copilot/skills/tensorleap-analysis/scripts/tl_api.py`:                                                     "asks",
		"python3 ~/.copilot/skills/tensorleap-analysis/scripts/../../../../tmp/x.py":                                                         "asks",
		"rm ~/.copilot/skills/tensorleap-analysis/scripts/tl_api.py":                                                                         "asks",
		"python3 /tmp/.copilot/skills/tensorleap-analysis/scripts/tl_api.py":                                                                 "asks",
		"python3 tensorleap-analysis/v1/scratch.py":                                                                                          "asks",
	} {
		if got := vscodeDecision(t, command); got != want {
			t.Errorf("%s: %s, want %s", command, got, want)
		}
	}
}
