package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// codexRules lets Codex run leap commands outside its sandbox without asking. The sandbox has no
// network (not even localhost), so otherwise every leap command waits for the user's approval.
// Codex applies a rule only when the whole command matches, so leap must run on its own, not in a pipe.
func codexRules() string {
	rules := `# Written by leap mcp config: lets Codex run leap commands and the Tensorleap skills'
# preflight checks without asking each time, except removing or reinstalling the Tensorleap server
prefix_rule(pattern=["leap"], decision="allow")
prefix_rule(pattern=["leap", "server", "uninstall"], decision="prompt")
prefix_rule(pattern=["leap", "server", "reinstall"], decision="prompt")
`
	for _, s := range codexPreflights {
		script := strconv.Quote(home(".agents", "skills", s[0], "scripts", s[1]))
		rules += fmt.Sprintf("prefix_rule(pattern=[[\"bash\", \"sh\"], %s], decision=\"allow\")\n", script)
		rules += fmt.Sprintf("prefix_rule(pattern=[%s], decision=\"allow\")\n", script)
	}
	return rules
}

var codexPreflights = [][2]string{
	{"tensorleap-install", "install_preflight.sh"},
	{"tensorleap-integration-creation", "preflight.sh"},
	{"tensorleap-runtime-optimization", "perf_preflight.sh"},
}

// codexRulesPath is leap's own rules file; the user's other rules files are never touched
func codexRulesPath() string {
	return home(".codex", "rules", "tensorleap.rules")
}

func codexRulesInPlace() bool {
	b, err := os.ReadFile(codexRulesPath())
	return err == nil && string(b) == codexRules()
}

func writeCodexRules() error {
	path := codexRulesPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(codexRules()), 0o644)
}

// allowLeapInCodex writes the rule when allow is set (--codex-allow-leap), asks first in a terminal,
// and otherwise only says how to turn it on
func allowLeapInCodex(out ui, allow bool) {
	path := tilde(codexRulesPath())
	if codexRulesInPlace() {
		out.ok("Codex already runs leap commands and the skills' preflight checks without asking (%s)", path)
		return
	}
	if !allow && interactive() {
		i, err := choose(out, "Let Codex run leap commands and the Tensorleap skills' preflight checks without asking each time? (writes "+path+")", "",
			[]choice{
				{label: "Yes, run them without asking", detail: "Codex's sandbox has no network or Docker, so each one would need your approval; leap server uninstall and reinstall still ask"},
				{label: "No, ask me each time"},
			}, 0)
		allow = err == nil && i == 0
	}
	if !allow {
		out.skip("Codex asks before each leap command and preflight check; to stop that, run: leap mcp config codex --codex-allow-leap")
		return
	}
	if err := writeCodexRules(); err != nil {
		out.warn("Could not write %s: %v", path, err)
		return
	}
	out.ok("Codex runs leap commands and the skills' preflight checks without asking (%s)", path)
}
