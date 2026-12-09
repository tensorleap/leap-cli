package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const vscodeAutoApproveSetting = "chat.tools.terminal.autoApprove"

const vscodeAutoApproveNote = `VS Code uses this list only after you turn it on once: at Copilot's first Allow prompt, open the arrow next to Allow and choose "Enable Auto Approve...".`

type vscodeRule struct {
	command string
	approve bool
}

func vscodeRules() []vscodeRule {
	homes := `~|\$HOME`
	if h, err := os.UserHomeDir(); err == nil {
		homes += "|" + regexp.QuoteMeta(filepath.ToSlash(h))
	}
	scripts := `(?:` + homes + `)/\.copilot/skills/tensorleap-[a-z0-9-]+/scripts/`
	return []vscodeRule{
		{"leap", true},
		{"leap server uninstall", false},
		{"leap server reinstall", false},
		{`/^(?:(?:python3?|bash|sh|\S*/bin/python3?(?:\.\d+)?)\s+)?` + scripts + `[A-Za-z0-9_-]+\.(?:py|sh)(?:\s|$)/`, true},
		{`/^(?:\S+\s+)?` + scripts + `notify_finish\.sh(?:\s|$)/`, false},
	}
}

func vscodeSettingsPaths() []string {
	server := home(".vscode-server", "data")
	machine := filepath.Join(server, "Machine", "settings.json")
	if inWSL() {
		return []string{machine}
	}
	desktop := filepath.Join(filepath.Dir(vscodeConfigPath()), "settings.json")
	if !exists(server) {
		return []string{desktop}
	}
	if exists(filepath.Dir(desktop)) {
		return []string{desktop, machine}
	}
	return []string{machine}
}

func vscodeLeapRulesInPlace() bool {
	for _, path := range vscodeSettingsPaths() {
		var settings map[string]json.RawMessage
		var rules map[string]any
		b, _ := os.ReadFile(path)
		if json.Unmarshal(b, &settings) != nil || json.Unmarshal(settings[vscodeAutoApproveSetting], &rules) != nil {
			return false
		}
		for _, r := range vscodeRules() {
			if rules[r.command] != r.approve {
				return false
			}
		}
	}
	return true
}

func addVSCodeLeapRules(path string) error {
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	src := old
	if len(bytes.TrimSpace(src)) == 0 {
		src = []byte("{}\n")
	}
	if !json.Valid(src) {
		return fmt.Errorf("%s is not plain JSON, so it was left as is", tilde(path))
	}
	for _, r := range vscodeRules() {
		if src, err = patchJSON(src, vscodeAutoApproveSetting, r.command, r.approve); err != nil {
			return fmt.Errorf("%s: %v, so it was left as is", tilde(path), err)
		}
	}
	if bytes.Equal(src, old) {
		return nil
	}
	_, err = writeWithBackup(path, old, src)
	return err
}

func vscodeLeapRulesSnippet() string {
	all := vscodeRules()
	rules := make([]string, len(all))
	for i, r := range all {
		rules[i] = fmt.Sprintf("%q: %t", r.command, r.approve)
	}
	return fmt.Sprintf("%q: {%s}", vscodeAutoApproveSetting, strings.Join(rules, ", "))
}

func allowLeapInVSCode(out ui, allow bool) {
	paths := vscodeSettingsPaths()
	shown := make([]string, len(paths))
	for i, p := range paths {
		shown[i] = tilde(p)
	}
	where := strings.Join(shown, " and ")
	if vscodeLeapRulesInPlace() {
		out.ok("VS Code's auto-approve list already has leap and the Tensorleap skills' scripts (%s)", where)
		out.detail("%s", vscodeAutoApproveNote)
		return
	}
	if !allow && interactive() {
		i, err := choose(out, "Let VS Code (Copilot) run leap commands and the Tensorleap skills' scripts without asking each time? (adds rules to "+where+")", "",
			[]choice{
				{label: "Yes, run them without asking", detail: "leap server uninstall, leap server reinstall and sending the skills' finish report still ask"},
				{label: "No, ask me each time"},
			}, 0)
		allow = err == nil && i == 0
	}
	if !allow {
		out.skip("VS Code asks before each leap command and skill script; to stop that, run: leap mcp config vscode --vscode-allow-leap")
		return
	}
	for _, p := range paths {
		if err := addVSCodeLeapRules(p); err != nil {
			out.warn("VS Code's auto-approve list was not changed: %v", err)
			out.detail("Add this to VS Code's user settings by hand: %s", vscodeLeapRulesSnippet())
			return
		}
	}
	out.ok("Added leap and the Tensorleap skills' scripts to the commands VS Code may run without asking (%s)", where)
	out.detail("leap server uninstall, leap server reinstall and sending the skills' finish report still ask.")
	out.detail("%s", vscodeAutoApproveNote)
}
