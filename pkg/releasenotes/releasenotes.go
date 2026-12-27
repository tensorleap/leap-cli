package releasenotes

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultURL = "https://raw.githubusercontent.com/tensorleap/helm-charts/master/RELEASE_NOTES.md"
	PageURL    = "https://github.com/tensorleap/helm-charts/blob/master/RELEASE_NOTES.md"
	URLEnv     = "TL_RELEASE_NOTES_URL"

	agentGuideEnd = "<!-- agent-guide:end -->"
	actionHeading = "Action required on upgrade"
	notAssessed   = "Not assessed"
	fetchTimeout  = 5 * time.Second
	maxNotesBytes = 4 << 20
)

var (
	releaseHeader = regexp.MustCompile(`(?m)^# Release Notes - v(\S+)[ \t]*$`)
	ticketLink    = regexp.MustCompile(`^\[[^\]]+\]\([^)]*\):\s*`)
)

type Action struct {
	Version string
	Title   string
	Lines   []string
}

type Release struct {
	Version  string
	Assessed bool
	Actions  []Action
}

type Summary struct {
	From       string
	To         string
	Actions    []Action
	NotChecked []string
	StartsAt   string
}

func Fetch(ctx context.Context, client *http.Client) (string, error) {
	url := os.Getenv(URLEnv)
	if url == "" {
		url = DefaultURL
	}
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("release notes request for %s: %w", url, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("get release notes from %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get release notes from %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxNotesBytes))
	if err != nil {
		return "", fmt.Errorf("read release notes from %s: %w", url, err)
	}
	return string(body), nil
}

func Parse(notes string) []Release {
	if i := strings.Index(notes, agentGuideEnd); i >= 0 {
		notes = notes[i+len(agentGuideEnd):]
	}
	headers := releaseHeader.FindAllStringSubmatchIndex(notes, -1)
	releases := make([]Release, 0, len(headers))
	for i, h := range headers {
		end := len(notes)
		if i+1 < len(headers) {
			end = headers[i+1][0]
		}
		releases = append(releases, parseRelease(notes[h[2]:h[3]], notes[h[1]:end]))
	}
	return releases
}

func parseRelease(version, body string) Release {
	release := Release{Version: version}
	inSection, unassessed := false, false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "## "):
			inSection = strings.Contains(line, actionHeading)
			release.Assessed = release.Assessed || inSection
		case line == "---":
			inSection = false
		case !inSection || line == "":
		case strings.HasPrefix(line, "### "):
			title := ticketLink.ReplaceAllString(strings.TrimPrefix(line, "### "), "")
			release.Actions = append(release.Actions, Action{Version: version, Title: title})
		case strings.HasPrefix(line, "- ") && len(release.Actions) > 0:
			last := &release.Actions[len(release.Actions)-1]
			last.Lines = append(last.Lines, strings.TrimPrefix(line, "- "))
		case strings.HasPrefix(line, notAssessed):
			unassessed = true
		}
	}
	release.Assessed = release.Assessed && !unassessed
	return release
}

func IsUpgrade(from, to string) bool {
	_, _, ok := versionRange(from, to)
	return ok
}

func versionRange(from, to string) (low, high [3]int, ok bool) {
	low, okLow := parseVersion(from)
	high, okHigh := parseVersion(to)
	return low, high, okLow && okHigh && slices.Compare(low[:], high[:]) < 0
}

func Between(releases []Release, from, to string) (Summary, bool) {
	low, high, ok := versionRange(from, to)
	if !ok {
		return Summary{}, false
	}
	type versioned struct {
		release Release
		version [3]int
	}
	var known []versioned
	for _, r := range releases {
		if v, ok := parseVersion(r.Version); ok {
			known = append(known, versioned{r, v})
		}
	}
	slices.SortFunc(known, func(a, b versioned) int { return slices.Compare(a.version[:], b.version[:]) })

	summary := Summary{From: strings.TrimPrefix(from, "v"), To: strings.TrimPrefix(to, "v")}
	targetFound := false
	for i, r := range known {
		if slices.Compare(r.version[:], low[:]) <= 0 || slices.Compare(r.version[:], high[:]) > 0 {
			continue
		}
		if i == 0 && r.version != [3]int{low[0], low[1], low[2] + 1} {
			summary.StartsAt = "v" + r.release.Version
		}
		summary.Actions = append(summary.Actions, r.release.Actions...)
		if !r.release.Assessed {
			summary.NotChecked = append(summary.NotChecked, "v"+r.release.Version)
		}
		targetFound = targetFound || r.version == high
	}
	if !targetFound {
		summary.NotChecked = append(summary.NotChecked, "v"+summary.To)
	}
	return summary, true
}

func (s Summary) Text() string {
	var b strings.Builder
	if len(s.Actions) == 0 {
		fmt.Fprintf(&b, "No upgrade action is recorded for %s to %s.\n", s.From, s.To)
	} else {
		fmt.Fprintf(&b, "%s (%s to %s):\n", actionHeading, s.From, s.To)
		for _, action := range s.Actions {
			fmt.Fprintf(&b, "\n  v%s: %s\n", action.Version, action.Title)
			for _, line := range action.Lines {
				fmt.Fprintf(&b, "    %s\n", line)
			}
		}
		b.WriteString("\n")
	}
	if len(s.NotChecked) > 0 {
		fmt.Fprintf(&b, "Not checked for upgrade actions: %s.\n", strings.Join(s.NotChecked, ", "))
	}
	if s.StartsAt != "" {
		fmt.Fprintf(&b, "The release notes start at %s: earlier releases were not checked.\n", s.StartsAt)
	}
	if len(s.Actions) > 0 || len(s.NotChecked) > 0 || s.StartsAt != "" {
		fmt.Fprintf(&b, "Release notes: %s\n", PageURL)
	}
	return b.String()
}

func parseVersion(version string) ([3]int, bool) {
	var parsed [3]int
	core, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), "-")
	parts := strings.Split(core, ".")
	if len(parts) != len(parsed) {
		return parsed, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return parsed, false
		}
		parsed[i] = n
	}
	return parsed, true
}
