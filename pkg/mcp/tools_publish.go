package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type PublishIn struct {
	Dir string `json:"dir" jsonschema:"absolute path of the export directory tl_export_analysis wrote, holding the finished report.json"`
}

type PublishResult struct {
	Link     string `json:"link" jsonschema:"opens the report in the Tensorleap UI"`
	ReportID string `json:"reportId"`
	Title    string `json:"title"`
}

// the report.json fields that name the report in the UI
type reportSpec struct {
	SchemaVersion json.RawMessage `json:"schemaVersion"`
	Project       string          `json:"project"`
	Version       string          `json:"version"`
	Summary       string          `json:"summary"`
}

func (s *Server) addPublishTool(srv *sdk.Server) {
	closed := false
	sdk.AddTool(srv, &sdk.Tool{Name: "tl_publish_report",
		Description: "Publish the finished report of an analysis export (its report.json) to the Tensorleap server, which shows it in the project's Reports tab in the UI; the returned link opens it. Every publish adds a new report in that tab. Call it once report.json is written and checked; dir is the export directory tl_export_analysis wrote.",
		Annotations: &sdk.ToolAnnotations{Title: "Publish report", ReadOnlyHint: false, IdempotentHint: true, OpenWorldHint: &closed}},
		s.publishReport)
}

var tagRe = regexp.MustCompile(`<[^>]+>`)

func (s *Server) publishReport(ctx context.Context, _ *sdk.CallToolRequest, in PublishIn) (*sdk.CallToolResult, PublishResult, error) {
	if !filepath.IsAbs(in.Dir) {
		return nil, PublishResult{}, errors.New("dir must be an absolute path")
	}
	dir := filepath.Clean(in.Dir)
	var m manifest
	if raw, err := os.ReadFile(filepath.Join(dir, "manifest.json")); err != nil || json.Unmarshal(raw, &m) != nil || m.ProjectID == "" || m.VersionID == "" {
		return nil, PublishResult{}, fmt.Errorf("%s holds no manifest.json written by tl_export_analysis; pass the export directory", dir)
	}
	path := filepath.Join(dir, "report.json")
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, PublishResult{}, fmt.Errorf("no report.json in %s; write the report first", dir)
	}
	var spec reportSpec
	if err := json.Unmarshal(content, &spec); err != nil {
		return nil, PublishResult{}, fmt.Errorf("%s is not a report: %v", path, err)
	}
	if len(spec.SchemaVersion) == 0 {
		// A skill copy that does not update itself (AGENTS.md, a copy committed to the project) can be older than this CLI.
		return nil, PublishResult{}, fmt.Errorf("%s was written by an older analysis skill (it has no schemaVersion); update the Tensorleap skills to the ones this leap CLI ships with (`leap mcp config`, or reinstall a copy kept in the project), then write the report again", path)
	}
	title := m.Version
	if spec.Project != "" && spec.Version != "" {
		title = spec.Project + " / " + spec.Version
	}
	if title == "" {
		title = "Analysis report"
	}
	// The server checks the content and names what is wrong with it, so it goes as written.
	req := map[string]any{"projectId": m.ProjectID, "versionId": m.VersionID, "title": title,
		"summary": plainText(spec.Summary), "content": json.RawMessage(content)}
	var out struct {
		Report struct {
			Cid   string `json:"cid"`
			Title string `json:"title"`
		} `json:"report"`
		LinkPath string `json:"linkPath"`
		// the address the user's browser opens the UI at, which is not the one leap calls when the
		// server is on a remote machine; a server too old to know it sends only the path
		Link string `json:"link"`
	}
	if err := s.client.Post(ctx, "analysis-reports/publish", req, &out); err != nil {
		var apiErr *APIError
		// no publish endpoint at all, or one that still wants the report as an HTML file
		if errors.As(err, &apiErr) && (apiErr.Status == 404 && strings.Contains(apiErr.Body, "Cannot POST") ||
			apiErr.Status == 400 && strings.Contains(apiErr.Body, "required property 'html'")) {
			return nil, PublishResult{}, fmt.Errorf("this Tensorleap server is too old to show this report; upgrade the server (the report stays at %s)", path)
		}
		return nil, PublishResult{}, explain(err)
	}
	link := out.Link
	if link == "" {
		link = s.client.UIBase() + out.LinkPath
	}
	return nil, PublishResult{Link: link, ReportID: out.Report.Cid, Title: out.Report.Title}, nil
}

// plainText flattens one of report.json's marked-up texts into one line of text
func plainText(fragment string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(fragment, " "))), " ")
}
