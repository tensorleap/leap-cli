package releasenotes

import (
	"os"
	"reflect"
	"testing"
)

func sampleReleases(t *testing.T) []Release {
	t.Helper()
	notes, err := os.ReadFile("testdata/RELEASE_NOTES.md")
	if err != nil {
		t.Fatal(err)
	}
	return Parse(string(notes))
}

func TestUpgradeOverSeveralReleasesCollectsTheirActionsOldestFirst(t *testing.T) {
	summary, ok := Between(sampleReleases(t), "1.6.129", "1.6.132")
	if !ok {
		t.Fatal("1.6.129 to 1.6.132 is an upgrade")
	}
	want := `Action required on upgrade (1.6.129 to 1.6.132):

  v1.6.130: H5 model import removed
    Who: anyone who uploads models
    Affected if: you upload H5 (Keras) models
    Do: before the upgrade, convert each H5 model to ONNX and upload the ONNX file
    Otherwise: the upload of an H5 model fails

  v1.6.130: Metadata type check is strict
    Who: integration authors
    Affected if: a metadata function returns a numpy value
    Do: after the upgrade, return a Python int, float or str
    Otherwise: the evaluation fails on the first sample

  v1.6.132: Projects can be renamed from the CLI
    Who: script authors
    Affected if: a script calls the rename command with --name
    Do: after the upgrade, use --new-name
    Otherwise: the command fails

Release notes: ` + PageURL + "\n"
	if got := summary.Text(); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReleasesNobodyAssessedAreNamed(t *testing.T) {
	cases := []struct {
		from, to   string
		notChecked []string
		startsAt   string
		actions    int
	}{
		{"1.6.130", "1.6.131", nil, "", 0},
		{"1.6.128", "1.6.129", []string{"v1.6.129"}, "", 0},
		{"1.6.100", "1.6.130", []string{"v1.6.129"}, "v1.6.129", 2},
		{"1.6.132", "1.6.133", []string{"v1.6.133"}, "", 0},
	}
	for _, c := range cases {
		summary, ok := Between(sampleReleases(t), c.from, c.to)
		if !ok {
			t.Fatalf("%s to %s is an upgrade", c.from, c.to)
		}
		if !reflect.DeepEqual(summary.NotChecked, c.notChecked) || summary.StartsAt != c.startsAt || len(summary.Actions) != c.actions {
			t.Errorf("%s to %s: %+v", c.from, c.to, summary)
		}
	}
}

func TestVersionsCompareAsNumbers(t *testing.T) {
	releases := Parse("# Release Notes - v1.6.9\n\n## Action required on upgrade\n\n### [EN-1](u): nine\n\n- Do: a\n\n---\n\n" +
		"# Release Notes - v1.6.10\n\n## Action required on upgrade\n\n### [EN-2](u): ten\n\n- Do: b\n")
	summary, ok := Between(releases, "1.6.9", "1.6.10")
	if !ok || len(summary.Actions) != 1 || summary.Actions[0].Title != "ten" || len(summary.NotChecked) != 0 {
		t.Fatalf("%v %+v", ok, summary)
	}
}
