package model

import (
	"testing"
	"time"

	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
)

func job(sub tensorleapapi.JobSubType, status tensorleapapi.JobStatus, minute int, explorePopulations tensorleapapi.StatusEnum) tensorleapapi.Job {
	j := tensorleapapi.Job{SubType: &sub, Status: status, CreatedAt: time.Date(2026, 11, 30, 12, minute, 0, 0, time.UTC)}
	if explorePopulations != "" {
		j.EventsSnapshot = &tensorleapapi.EventsSnapshot{Events: []tensorleapapi.JobEvent{{Id: explorePopulationsStepId, Status: explorePopulations}}}
	}
	return j
}

func TestCalcVersionStatusMatchesUI(t *testing.T) {
	code := "code-1"
	pushed := job(tensorleapapi.JOBSUBTYPE_PUSH, tensorleapapi.JOBSTATUS_FINISHED, 0, "")
	evaluate := tensorleapapi.JOBSUBTYPE_EVALUATE

	tests := []struct {
		name    string
		version tensorleapapi.SlimVersion
		want    VersionStatus
	}{
		{
			// EN-2671: the UI shows ✗, the push picker showed ✔.
			name: "evaluate failed before its data was ready",
			version: tensorleapapi.SlimVersion{CodeSnapshotId: &code, Jobs: []tensorleapapi.Job{
				pushed, job(evaluate, tensorleapapi.JOBSTATUS_FAILED, 1, tensorleapapi.STATUSENUM_UNSTARTED),
			}},
			want: VersionStatus_FAILED,
		},
		{
			name: "evaluate failed after its data was ready",
			version: tensorleapapi.SlimVersion{CodeSnapshotId: &code, Jobs: []tensorleapapi.Job{
				pushed, job(evaluate, tensorleapapi.JOBSTATUS_FAILED, 1, tensorleapapi.STATUSENUM_FINISHED),
			}},
			want: VersionStatus_FINISHED,
		},
		{
			name: "evaluate running",
			version: tensorleapapi.SlimVersion{CodeSnapshotId: &code, Jobs: []tensorleapapi.Job{
				pushed, job(evaluate, tensorleapapi.JOBSTATUS_STARTED, 1, ""),
			}},
			want: VersionStatus_RUNNING,
		},
		{
			// The old picker drew ✖ for every version without a model.
			name:    "code only, no model, no jobs",
			version: tensorleapapi.SlimVersion{CodeSnapshotId: &code},
			want:    VersionStatus_FINISHED,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, _ := CalcVersionStatus(&tt.version); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
