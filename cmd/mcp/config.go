package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tensorleap/leap-cli/pkg/analytics"
	"github.com/tensorleap/leap-cli/pkg/auth"
	"github.com/tensorleap/leap-cli/pkg/hint"
	mcpPkg "github.com/tensorleap/leap-cli/pkg/mcp"
	"github.com/tensorleap/leap-cli/pkg/version"
)

const (
	skillsRepo      = "tensorleap/skills"
	marketplaceName = "tensorleap"
	analysisPlugin  = "analysis@tensorleap"
)

// ponytail: the skills leap knows by name. A skill added later reaches skill folders with the next
// self-update (it reinstalls them all); Claude Code gets a new plugin only once it is listed here.
var (
	skillNames    = []string{"tensorleap-analysis", "tensorleap-install", "tensorleap-integration-creation", "tensorleap-runtime-optimization", "tensorleap-troubleshoot", "tensorleap-aggressor-fixing"}
	claudePlugins = []string{analysisPlugin, "installer@tensorleap", "integration@tensorleap", "optimization@tensorleap", "troubleshooting@tensorleap"}
)

// ErrShown is returned after a failure was already printed, so the CLI exits 1 without a second message
var ErrShown = errors.New("")

var errShown = ErrShown

// sendEvent is analytics.SendEvent; tests replace it
var sendEvent = analytics.SendEvent

func newConfigCmd() *cobra.Command {
	var envName string
	var printOnly, noSkills, codexAllowLeap, cursorAllowNotes, cursorAllowLeap, claudeAllowLeap, vscodeAllowLeap bool
	licenseFlag := auth.NewLicenseFlag()
	cmd := &cobra.Command{
		Use:   "config [" + strings.Join(clientNames, "|") + "]",
		Short: "Connect an AI assistant to Tensorleap (MCP server and skills)",
		Long: `Sets up an AI assistant for Tensorleap: registers the Tensorleap MCP server in the
assistant's configuration, installs every Tensorleap skill where the assistant supports them,
and, once you are signed in, checks that the server answers. Run it right after installing
leap, before you have a Tensorleap server. It ends with the next thing to ask the assistant:
install Tensorleap, integrate your model, or analyze it, depending on where you are; leap
server install, leap auth login and leap push --eval suggest the steps after it, once each.

With --license-token (or --license-file), it also saves the license from the Tensorleap
signup page, and leap server install applies it, from any account on this machine, so you
never paste the token into the assistant's chat:

  leap mcp config --license-token <token from the signup page>

Claude Code gets the 'analysis' (MCP server and skill), 'installer', 'integration',
'optimization' and 'troubleshooting' plugins. Skills already installed are left alone; each keeps
itself up to date.
Codex runs commands in a sandbox without network, so it would ask before every leap command; in a
terminal leap offers to let it run them without asking (--codex-allow-leap does it without the
question). Cursor asks before each write to the install skill's notes (<data dir>/install-notes.md);
in a terminal leap offers to allow writing that one file (--cursor-allow-install-notes does it
without the question). Claude Code and Cursor ask before each leap command; in a terminal leap offers
to let them run leap commands without asking, except leap server uninstall and leap server reinstall
(--claude-allow-leap and --cursor-allow-leap do it without the question). VS Code (Copilot) asks before
each terminal command; in a terminal leap offers to add leap and the Tensorleap skills' scripts to VS
Code's auto-approve list, except leap server uninstall, leap server reinstall and the script that sends
the skills' finish report (--vscode-allow-leap does it without the question). VS Code uses the list
once you choose "Enable Auto Approve..." next to Allow at Copilot's first prompt. Use --print to see
the configuration without changing anything.`,
		Example: "  leap mcp config\n" +
			"  leap mcp config --license-token <token>\n" +
			"  leap mcp config cursor\n" +
			"  leap mcp config vscode --env prod\n" +
			"  leap mcp config codex --print",
		ValidArgs:     clientNames,
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			out := ui{w: cmd.OutOrStdout()}
			// checked before anything changes, so a bad token leaves nothing saved or configured
			var license, licenseEmail string
			var a *assistant
			licenseSaved := false
			// the first step after signup, so it is counted whether it worked or not
			defer func() {
				props := map[string]interface{}{"success": err == nil, "license_saved": licenseSaved, "print_only": printOnly}
				if a != nil {
					props["assistant"] = a.id
					if a.id == "codex" && !printOnly {
						props["codex_allow_leap"] = codexRulesInPlace()
					}
					if a.id == "cursor" && !printOnly {
						props["cursor_allow_install_notes"] = cursorRulesInPlace(cursorInstallNotesRule())
						props["cursor_allow_leap"] = cursorRulesInPlace(cursorLeapRules(cmd.Root())...)
					}
					if a.id == "claude-code" && !printOnly {
						props["claude_allow_leap"] = claudeRulesInPlace()
					}
					if a.id == "vscode" && !printOnly {
						props["vscode_allow_leap"] = vscodeLeapRulesInPlace()
					}
				}
				// --print changes nothing, so the token's email isn't sent either: analytics would save it
				if licenseEmail != "" && !printOnly {
					props["email"] = licenseEmail
				}
				sendEvent(analytics.EventMcpConfig, props)
			}()
			if licenseFlag.HasLicense() {
				if license, err = licenseFlag.PrepareLicenseToken(); err != nil {
					out.text("Could not read the license file: %v", err)
					return errShown
				}
				if licenseEmail, err = auth.LicenseEmail(license); err != nil {
					out.text("%s", err.Error())
					return errShown
				}
			}
			asking := len(args) == 0 && interactive()
			if asking {
				out.title("Connect an AI assistant to Tensorleap")
			}
			a, err = pickAssistant(out, args)
			if errors.Is(err, errCancelled) {
				out.text("Cancelled; nothing was changed.")
				return errShown
			}
			if err != nil {
				out.text("%s", err.Error())
				return errShown
			}
			if envName == "" && asking {
				if envName, err = pickEnv(out); errors.Is(err, errCancelled) {
					out.text("Cancelled; nothing was changed.")
					return errShown
				}
			}
			bin, err := leapPath()
			if err != nil {
				return err
			}
			serverArgs := []string{"mcp"}
			if envName != "" {
				serverArgs = append(serverArgs, "--env", envName)
			}
			if printOnly {
				printConfig(cmd.OutOrStdout(), a.id, bin, serverArgs, cursorLeapRules(cmd.Root())...)
				if license != "" {
					out.text("\nYour license was not saved (--print changes nothing); run the command again without --print to save it.")
				}
				return nil
			}
			if !asking {
				out.title("Connecting " + a.title + " to Tensorleap")
			}
			if license != "" {
				if err = auth.SaveLicense(license); err != nil {
					out.fail("Could not save your Tensorleap license: %v", err)
					return errShown
				}
				licenseSaved = true
				use := "leap server install will use it"
				if auth.ShareLicense(license) == nil {
					use += ", from any account on this machine"
				}
				out.ok("Saved your Tensorleap license (%s); %s.", licenseEmail, use)
			}
			return setup(cmd.Context(), out, a, bin, serverArgs, envName, !noSkills, allowRules{codexLeap: codexAllowLeap, cursorNotes: cursorAllowNotes, cursorLeap: cursorAllowLeap, claudeLeap: claudeAllowLeap, vscodeLeap: vscodeAllowLeap, cursorLeapRules: cursorLeapRules(cmd.Root())})
		},
	}
	cmd.Flags().StringVar(&envName, "env", "", "Pin a 'leap auth' environment instead of following the current one")
	cmd.Flags().BoolVar(&printOnly, "print", false, "Print the configuration to add by hand; change nothing")
	cmd.Flags().BoolVar(&noSkills, "no-skills", false, "Register the MCP server only, without the Tensorleap skills")
	cmd.Flags().BoolVar(&codexAllowLeap, "codex-allow-leap", false, "Codex: let it run leap commands without asking each time, without the question (writes ~/.codex/rules/tensorleap.rules)")
	cmd.Flags().BoolVar(&cursorAllowLeap, "cursor-allow-leap", false, "Cursor: let it run leap commands without asking each time, except removing or reinstalling the server, without the question (adds Shell rules to ~/.cursor/cli-config.json)")
	cmd.Flags().BoolVar(&claudeAllowLeap, "claude-allow-leap", false, "Claude Code: let it run leap commands without asking each time, except removing or reinstalling the server, without the question (adds permission rules to ~/.claude/settings.json)")
	cmd.Flags().BoolVar(&cursorAllowNotes, "cursor-allow-install-notes", false, "Cursor: let it write the install notes (<data dir>/install-notes.md) without asking, without the question (adds one Write rule to ~/.cursor/cli-config.json)")
	cmd.Flags().BoolVar(&vscodeAllowLeap, "vscode-allow-leap", false, "VS Code: let Copilot run leap commands and the Tensorleap skills' scripts without asking each time, except leap server uninstall and reinstall and the finish report, without the question (adds rules to chat.tools.terminal.autoApprove in VS Code's user settings)")
	licenseFlag.AddFlags(cmd)
	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		fmt.Fprintf(c.OutOrStdout(), "%s\nRun 'leap mcp config --help' for usage.\n", err)
		return errShown
	})
	return cmd
}

func pickAssistant(out ui, args []string) (*assistant, error) {
	if len(args) == 1 {
		if a := findAssistant(args[0]); a != nil {
			return a, nil
		}
		hint := ""
		if c := closest(args[0], clientNames); c != "" {
			hint = fmt.Sprintf(" Did you mean %s?", c)
		}
		return nil, fmt.Errorf("%q is not an assistant leap can set up.%s\nChoose one of: %s", args[0], hint, strings.Join(clientNames, ", "))
	}
	if !interactive() {
		return nil, fmt.Errorf("Which assistant? Run: leap mcp config <%s>", strings.Join(clientNames, "|"))
	}
	choices := make([]choice, len(assistants))
	def := -1
	for i, a := range assistants {
		choices[i] = choice{label: a.title, detail: "MCP server"}
		if a.skillsTool != "" || a.id == "claude-code" {
			choices[i].detail = "MCP server + skills"
		}
		if a.detect() {
			choices[i].badge = "● installed"
			if def < 0 {
				def = i
			}
		}
	}
	i, err := choose(out, "Which AI assistant should read your Tensorleap analysis?", "Assistant", choices, max(def, 0))
	if err != nil {
		return nil, err
	}
	return &assistants[i], nil
}

// pickEnv asks which server when there is more than one leap environment; "" keeps the current one
func pickEnv(out ui) (string, error) {
	envs := auth.GetEnvs()
	if len(envs) < 2 {
		return "", nil
	}
	current := currentEnvName()
	// the current server first, then by name, so the list never reorders between runs
	sort.SliceStable(envs, func(i, j int) bool {
		if (envs[i].Name == current) != (envs[j].Name == current) {
			return envs[i].Name == current
		}
		return envs[i].Name < envs[j].Name
	})
	choices := make([]choice, len(envs))
	def := 0
	for i, e := range envs {
		choices[i] = choice{label: e.Name, detail: mcpPkg.NewClient(e.ApiUrl, "").UIBase()}
		if e.Name == current {
			choices[i].badge = "● current"
			def = i
		}
	}
	i, err := choose(out, "Which Tensorleap server?", "Server", choices, def)
	if err != nil {
		return "", err
	}
	if envs[i].Name == current {
		return "", nil
	}
	return envs[i].Name, nil
}

type allowRules struct {
	codexLeap, cursorNotes, cursorLeap, claudeLeap, vscodeLeap bool
	cursorLeapRules                                            []string
}

func setup(ctx context.Context, out ui, a *assistant, bin string, serverArgs []string, envName string, withSkills bool, allow allowRules) error {
	env, err := chooseEnv(envName)
	signedIn := err == nil
	if err != nil && !errors.Is(err, auth.ErrNotLoggedIn) {
		out.fail("%s", err)
		return errShown
	}
	var st *mcpPkg.ServerStatus
	if signedIn {
		if st, err = showStatus(ctx, out, mcpPkg.NewClient(env.ApiUrl, env.ApiKey)); err != nil {
			return errShown
		}
		if st == nil {
			out.detail("The assistant is still set up; it connects once the server is reachable.")
		}
	} else {
		out.skip("Not signed in to Tensorleap yet; the assistant connects once you are")
	}

	entry := serverEntry{Command: bin, Args: serverArgs}
	if a.id == "claude-code" {
		if err = setupClaudeCode(out, entry, envName, withSkills); err != nil {
			return err
		}
		allowLeapInClaudeCode(out, allow.claudeLeap)
	} else {
		configureFile(out, a, entry)
		if a.id == "codex" {
			allowLeapInCodex(out, allow.codexLeap)
		}
		if a.id == "cursor" {
			allowInstallNotesInCursor(out, allow.cursorNotes)
			allowLeapInCursor(out, allow.cursorLeap, allow.cursorLeapRules)
		}
		if a.id == "vscode" {
			allowLeapInVSCode(out, allow.vscodeLeap)
		}
		if withSkills {
			installSkills(out, a)
		} else {
			out.skip("Skills: skipped (--no-skills)")
		}
	}

	showAccess(out, st)

	hint.SetAssistant(a.title)
	out.text("\n%s %s.", okStyle.Render("Done."), a.restart)
	// the first step that fits; later ones come from leap server install, leap auth login and leap push --eval
	switch {
	case st != nil && len(st.Projects) > 0:
		hint.Show(out.w, "Then", hint.Report, hint.Manual{}, st.Projects[0])
	case signedIn:
		hint.Show(out.w, "Then", hint.Integrate, hint.Manual{})
	case hint.Show(out.w, "Then", hint.Install, hint.Manual{}):
		out.detail("Already have a Tensorleap server? Sign in instead: leap auth login")
	}
	out.text("")
	return nil
}

func configureFile(out ui, a *assistant, entry serverEntry) {
	path, key := configFile(a.id)
	plain := entry
	if a.id == "vscode" {
		entry = vscodeEntry(entry, key)
	}
	var backup string
	var err error
	if a.id == "codex" {
		backup, err = upsertCodexTOML(path, entry)
	} else {
		backup, err = upsertJSON(path, key, entry)
	}
	switch {
	case errors.Is(err, errUnchanged):
		out.ok("%s already has the Tensorleap MCP server (%s)", a.title, tilde(path))
	case err != nil:
		out.fail("Could not update %s: %v", tilde(path), err)
		out.detail("Add this by hand (leap mcp config %s --print shows it in full):", a.id)
		var buf bytes.Buffer
		printConfig(&buf, a.id, entry.Command, entry.Args)
		out.detail("%s", strings.TrimSpace(buf.String()))
	default:
		out.ok("Added the Tensorleap MCP server to %s", tilde(path))
		if backup != "" {
			out.detail("previous version saved as %s", tilde(backup))
		}
	}
	if a.id == "vscode" {
		if old := vscodeConfigPath(); old != path && hasServer(old, "servers") {
			// VS Code keeps using an earlier entry and disables the one in Copilot's file, so both must
			// start the same leap; its Migrate also refuses entries that differ
			_, _ = upsertJSON(old, "servers", vscodeEntry(plain, "servers"))
			out.detail("An earlier entry is still in %s. VS Code marks it 'Migration available': choose Migrate there, which only removes it.", tilde(old))
		}
		if inWSL() {
			out.detail("%s", wslVSCodeNote)
		}
		if key == "mcpServers" {
			out.detail("VS Code asks once whether to trust the tensorleap server: choose Trust.")
		}
		out.detail("Copilot Business/Enterprise: an organization admin must allow 'MCP servers in Copilot'.")
		out.detail("%s", copilotModelNote)
	}
}

// copilotModelNote: Copilot's default (auto) model can be too weak for writing an integration and its report
const copilotModelNote = "Choose Claude Sonnet or a more capable model in Copilot's model picker. Smaller models often can't finish a Tensorleap integration."

// vscodeEntry adds what VS Code's files require: both name the transport, Copilot's also lists the tools
func vscodeEntry(entry serverEntry, key string) serverEntry {
	entry.Type = "stdio"
	if key == "mcpServers" {
		entry.Tools = []string{"*"}
	}
	return entry
}

// hasServer reports whether a JSON config has <key>.tensorleap
func hasServer(path, key string) bool {
	var doc, servers map[string]json.RawMessage
	b, _ := os.ReadFile(path)
	return json.Unmarshal(b, &doc) == nil && json.Unmarshal(doc[key], &servers) == nil && servers["tensorleap"] != nil
}

// wslVSCodeNote: a VS Code window opened on the Windows side never loads what leap writes inside WSL
const wslVSCodeNote = "WSL: only a VS Code window connected to WSL reads this file (open your folder with 'code .' from WSL); it starts leap inside WSL."

func installSkills(out ui, a *assistant) {
	if a.skillsTool == "" {
		out.skip("Skills: %s adds skills only through its own settings; the MCP tools work on their own", a.title)
		return
	}
	if hasSkills(a) {
		out.ok("%s already has the Tensorleap skills (%s); they keep themselves up to date", a.title, a.skillsDir)
		return
	}
	cmdline := fmt.Sprintf("curl -fsSL https://raw.githubusercontent.com/%s/%s/install.sh | sh -s -- --tool %s --global --ref %s",
		skillsRepo, version.SkillsRef, a.skillsTool, version.SkillsRef)
	if !onPath("curl") || !onPath("sh") {
		out.warn("Skills not installed: this needs curl and sh. Install them with:")
		out.command(cmdline)
		return
	}
	var res []byte
	var err error
	spin(out.w, "Installing the Tensorleap skills…", func() { res, err = exec.Command("sh", "-c", cmdline).CombinedOutput() })
	// curl | sh exits 0 when curl fetched nothing (offline, or a ref with no install.sh)
	if err == nil && !hasSkills(a) {
		err = fmt.Errorf("nothing was installed; check the connection and that tensorleap/skills has the tag %s", version.SkillsRef)
	}
	if err != nil {
		out.warn("Skills not installed: %v", err)
		out.detail("%s", strings.TrimSpace(string(res)))
		out.detail("Retry with:")
		out.command(cmdline)
		return
	}
	out.ok("Installed the Tensorleap skills in %s (analysis, install, integration, optimization, troubleshooting, fixing)", a.skillsDir)
}

func hasSkills(a *assistant) bool {
	dir := home(strings.TrimPrefix(a.skillsDir, "~/"))
	for _, s := range skillNames {
		if !exists(filepath.Join(dir, s, "SKILL.md")) {
			return false
		}
	}
	return true
}

// Claude Code gets the Tensorleap plugins, which update through the marketplace. The analysis plugin carries the
// MCP server and follows the current leap environment; another environment is registered on its own.
func setupClaudeCode(out ui, entry serverEntry, envName string, withSkills bool) error {
	current := currentEnvName()
	pinned := envName != "" && envName != current
	if pinned && withSkills && interactive() {
		i, cerr := choose(out, fmt.Sprintf("The analysis plugin always uses your current leap environment (%s). How should Claude Code reach %s?", current, envName), "",
			[]choice{
				{label: "Make " + envName + " my current environment", detail: "MCP server + skills; same as leap auth select " + envName},
				{label: "Keep " + current + " current, add " + envName + " on its own", detail: "MCP server only, without the skills"},
			}, 0)
		if cerr != nil {
			out.text("Cancelled; nothing was changed.")
			return errShown
		}
		if i == 0 {
			if err := auth.UseEnv(envName); err != nil {
				out.fail("%s", err)
				return errShown
			}
			out.ok("Current leap environment is now %s", envName)
			pinned = false
		}
	}
	if !onPath("claude") {
		out.warn("The claude command is not on your PATH, so finish the setup inside Claude Code:")
		if withSkills && !pinned {
			printPluginCommands(out, claudePlugins)
		} else {
			out.command(claudeAddLine(entry))
		}
		return nil
	}
	if withSkills && !pinned {
		// Claude Code refuses to add a known marketplace from another ref, and removing it uninstalls its plugins
		moved := claudeMarketplaceMoved()
		missing := missingClaudePlugins()
		if moved {
			missing = claudePlugins
		}
		if len(missing) == 0 {
			out.ok("Claude Code already has the Tensorleap plugins; they keep themselves up to date")
		} else {
			var res []byte
			var err error
			spin(out.w, "Installing the Tensorleap plugins in Claude Code…", func() {
				if moved {
					_ = exec.Command("claude", "plugin", "marketplace", "remove", marketplaceName).Run()
				}
				res, err = exec.Command("claude", "plugin", "marketplace", "add", skillsMarketplace()).CombinedOutput()
				if err != nil && bytes.Contains(bytes.ToLower(res), []byte("already")) {
					err = nil
				}
				// re-adding a known marketplace doesn't refresh it, and an old copy may predate some plugins
				if err == nil {
					res, err = exec.Command("claude", "plugin", "marketplace", "update", marketplaceName).CombinedOutput()
				}
				for _, p := range missing {
					if err != nil {
						break
					}
					res, err = exec.Command("claude", "plugin", "install", p).CombinedOutput()
				}
			})
			if err != nil {
				out.fail("Could not install the Tensorleap plugins: %s", strings.TrimSpace(string(res)))
				out.detail("Inside Claude Code, run instead:")
				if moved {
					out.command("/plugin marketplace remove " + marketplaceName)
				}
				printPluginCommands(out, missing)
				return errShown
			}
			out.ok("Installed the Tensorleap plugins in Claude Code: %s", strings.Join(missing, ", "))
		}
		// an older stand-alone registration would show every tool twice
		if exec.Command("claude", "mcp", "get", "tensorleap").Run() == nil {
			_ = exec.Command("claude", "mcp", "remove", "tensorleap", "--scope", "user").Run()
			out.detail("removed your earlier stand-alone 'tensorleap' entry; the plugin replaces it")
		}
		if env := currentEnvName(); env != "" {
			out.detail("the analysis plugin follows your current leap environment (%s); change it with: leap auth select", env)
		}
		return nil
	}
	_ = exec.Command("claude", "mcp", "remove", "tensorleap", "--scope", "user").Run()
	args := append([]string{"mcp", "add", "--scope", "user", "tensorleap", "--", entry.Command}, entry.Args...)
	if res, err := exec.Command("claude", args...).CombinedOutput(); err != nil {
		out.fail("Could not register the MCP server: %s", strings.TrimSpace(string(res)))
		return errShown
	}
	out.ok("Registered the Tensorleap MCP server in Claude Code (all your projects)")
	switch {
	case !withSkills:
		out.skip("Skills: skipped (--no-skills)")
	case pinned:
		out.skip("Skills: not installed; the analysis plugin follows your current environment (%s)", current)
	}
	return nil
}

// skillsMarketplace pins Claude Code's marketplace to the skills this CLI ships with; the skills' own
// self-update moves the pin when the CLI is upgraded.
func skillsMarketplace() string {
	return skillsRepo + "#" + version.SkillsRef
}

func printPluginCommands(out ui, plugins []string) {
	out.command("/plugin marketplace add " + skillsMarketplace())
	out.command("/plugin marketplace update " + marketplaceName)
	for _, p := range plugins {
		out.command("/plugin install " + p)
	}
}

// claudeMarketplaceMoved is true when Claude Code has the Tensorleap marketplace at a ref other than this CLI's
func claudeMarketplaceMoved() bool {
	b, err := exec.Command("claude", "plugin", "marketplace", "list", "--json").Output()
	if err != nil {
		return false
	}
	var marketplaces []struct{ Name, Ref string }
	if json.Unmarshal(b, &marketplaces) != nil {
		return false
	}
	for _, m := range marketplaces {
		if m.Name == marketplaceName {
			return m.Ref != version.SkillsRef
		}
	}
	return false
}

func missingClaudePlugins() []string {
	var missing []string
	for _, p := range claudePlugins {
		if !hasClaudePlugin(p) {
			missing = append(missing, p)
		}
	}
	return missing
}

func claudeAddLine(entry serverEntry) string {
	return fmt.Sprintf("claude mcp add --scope user tensorleap -- %s %s", shellQuote(entry.Command), strings.Join(entry.Args, " "))
}

func currentEnvName() string {
	return auth.GetCurrentEnv().Name
}

// hasClaudePlugin reads Claude Code's plugin registry; CLAUDE_CONFIG_DIR moves it
func hasClaudePlugin(id string) bool {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		dir = home(".claude")
	}
	b, err := os.ReadFile(filepath.Join(dir, "plugins", "installed_plugins.json"))
	if err != nil {
		return false
	}
	var reg struct {
		Plugins map[string]any `json:"plugins"`
	}
	return json.Unmarshal(b, &reg) == nil && reg.Plugins[id] != nil
}

// leapPath prefers the PATH entry (e.g. /usr/local/bin/leap) over the resolved binary, so the
// configuration keeps working after an upgrade replaces a versioned install directory.
// GUI assistants don't inherit the shell PATH, hence an absolute path at all.
func leapPath() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	if onPathBin, err := exec.LookPath("leap"); err == nil {
		if abs, err := filepath.Abs(onPathBin); err == nil && sameFile(abs, self) {
			return abs, nil
		}
	}
	return self, nil
}

func sameFile(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

type serverEntry struct {
	Type    string   `json:"type,omitempty"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Tools   []string `json:"tools,omitempty"`
}

// printConfig is --print: the configuration to add by hand, changing nothing
func printConfig(w io.Writer, client, bin string, args []string, cursorRules ...string) {
	entry := serverEntry{Command: bin, Args: args}
	path, key := configFile(client)
	p := func(format string, a ...any) { fmt.Fprintf(w, format+"\n", a...) }
	switch client {
	case "claude-code":
		p("Claude Code: run this once to add Tensorleap to all your projects:\n")
		p("  %s\n", claudeAddLine(entry))
		// --env names are personal leap auth settings, so the shared file follows each user's current one
		p("To share it with your team instead, commit this as .mcp.json in the repository (it expects leap on everyone's PATH and uses each person's current leap auth environment):\n")
		p("%s", mustJSON(map[string]any{"mcpServers": map[string]any{"tensorleap": serverEntry{Command: "leap", Args: []string{"mcp"}}}}))
		p("\nTo let Claude Code run leap commands without asking each time (removing or reinstalling the server still asks), add to %s:\n", tilde(claudeSettingsPath()))
		p("%s", mustJSON(map[string]any{"permissions": map[string]any{"allow": claudeLeapAllow, "ask": claudeLeapAsk}}))
	case "codex":
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = fmt.Sprintf("%q", a)
		}
		p("OpenAI Codex: add to %s:\n", tilde(path))
		p("[mcp_servers.tensorleap]\ncommand = %q\nargs = [%s]", bin, strings.Join(quoted, ", "))
		p("\nTo let Codex run leap commands without asking each time, save this as %s:\n", tilde(codexRulesPath()))
		p("%s", strings.TrimSpace(codexRules))
	default:
		if client == "vscode" {
			entry = vscodeEntry(entry, key)
		}
		p("%s: add to %s:\n", findAssistant(client).title, tilde(path))
		p("%s", mustJSON(map[string]any{key: map[string]any{"tensorleap": entry}}))
		if client == "cursor" && len(cursorRules) > 0 {
			p("\nTo let Cursor run leap commands without asking each time (removing or reinstalling the server still asks), add to permissions.allow in %s:\n", tilde(cursorCLIConfigPath()))
			p("%s", mustJSON(cursorRules))
		}
		if client == "vscode" {
			if inWSL() {
				p("\n%s", wslVSCodeNote)
			}
			p("\nCopilot Business/Enterprise: the 'MCP servers in Copilot' policy is off by default; an organization admin must enable it.")
			p("%s", copilotModelNote)
		}
	}
}

func shellQuote(s string) string {
	if strings.ContainsAny(s, " '\"$`\\") {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}
	return s
}

func mustJSON(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
