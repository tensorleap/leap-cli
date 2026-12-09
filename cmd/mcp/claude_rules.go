package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

var askedServerCommands = map[string]bool{"uninstall": true, "reinstall": true}

var (
	claudeLeapAllow = []string{"Bash(leap:*)"}
	claudeLeapAsk   = []string{"Bash(leap server uninstall:*)", "Bash(leap server reinstall:*)"}
)

func claudeSettingsPath() string {
	return home(".claude", "settings.json")
}

type claudePermissions struct {
	Permissions *struct {
		Allow *[]string `json:"allow"`
		Ask   *[]string `json:"ask"`
	} `json:"permissions"`
}

func readClaudePermissions() (allow, ask []string, err error) {
	b, err := os.ReadFile(claudeSettingsPath())
	if err != nil || len(bytes.TrimSpace(b)) == 0 {
		return nil, nil, err
	}
	var c claudePermissions
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, nil, err
	}
	if c.Permissions != nil && c.Permissions.Allow != nil {
		allow = *c.Permissions.Allow
	}
	if c.Permissions != nil && c.Permissions.Ask != nil {
		ask = *c.Permissions.Ask
	}
	return allow, ask, nil
}

func claudeRulesInPlace() bool {
	allow, ask, err := readClaudePermissions()
	return err == nil && len(missingRules(allow, claudeLeapAllow)) == 0 && len(missingRules(ask, claudeLeapAsk)) == 0
}

func addClaudeRules() error {
	path := claudeSettingsPath()
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(bytes.TrimSpace(old)) == 0 {
		out, _ := json.MarshalIndent(map[string]any{"permissions": map[string]any{"allow": claudeLeapAllow, "ask": claudeLeapAsk}}, "", "  ")
		_, err := writeWithBackup(path, old, append(out, '\n'))
		return err
	}
	if !json.Valid(old) {
		return fmt.Errorf("%s is not plain JSON, so it was left as is", tilde(path))
	}
	allow, ask, err := readClaudePermissions()
	if err != nil {
		return fmt.Errorf("%s: permissions.allow or permissions.ask is not a list of rules, so it was left as is", tilde(path))
	}
	out := old
	if missing := missingRules(allow, claudeLeapAllow); len(missing) > 0 {
		out, err = patchJSON(out, "permissions", "allow", append(allow, missing...))
	}
	if missing := missingRules(ask, claudeLeapAsk); err == nil && len(missing) > 0 {
		out, err = patchJSON(out, "permissions", "ask", append(ask, missing...))
	}
	if err != nil {
		return fmt.Errorf("%s: %v, so it was left as is", tilde(path), err)
	}
	if bytes.Equal(out, old) {
		return nil
	}
	_, err = writeWithBackup(path, old, out)
	return err
}

func allowLeapInClaudeCode(out ui, allow bool) {
	path := tilde(claudeSettingsPath())
	if claudeRulesInPlace() {
		out.ok("Claude Code runs leap commands without asking, except removing or reinstalling the server (%s)", path)
		return
	}
	if !allow && interactive() {
		i, err := choose(out, "Let Claude Code run leap commands without asking each time? (adds permission rules to "+path+")", "",
			[]choice{
				{label: "Yes, run leap commands without asking", detail: "leap server uninstall and leap server reinstall still ask"},
				{label: "No, ask me each time"},
			}, 0)
		allow = err == nil && i == 0
	}
	if !allow {
		out.skip("Claude Code asks before each leap command; to stop that, run: leap mcp config claude-code --claude-allow-leap")
		return
	}
	if err := addClaudeRules(); err != nil {
		out.warn("Could not update %s: %v", path, err)
		return
	}
	out.ok("Claude Code runs leap commands without asking, except removing or reinstalling the server (%s)", path)
}
