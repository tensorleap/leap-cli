package model

import (
	"github.com/tensorleap/leap-cli/pkg/api"
	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
)

// The pipeline step whose output makes a version's evaluation usable. Same id
// as web-ui's POPULATION_EXPLORATION_STEP_ID.
const explorePopulationsStepId = "explore_populations"

// CalcVersionStatus returns which icon the UI's version control pane shows for
// the version, running, failed or done (the UI draws →, ✗, ✓; the CLI prints ▶,
// ✖, ✔), along with whether it has a model. It is a port of computeIntrinsicVersionState and StatusGlyph in
// web-ui src/version-control/version-state.ts and VersionsTable.tsx; keep them
// in step. States that draw the same icon in the UI are not told apart here,
// so OVERRIDDEN and PUSHED_OVERRIDE (both ✓) need no extra lookups.
func CalcVersionStatus(version *tensorleapapi.SlimVersion) (VersionStatus, bool, bool) {
	return versionStatus(version), version.HasModelId(), version.HasUploadedModel()
}

func versionStatus(version *tensorleapapi.SlimVersion) VersionStatus {
	jobs := version.Jobs

	for _, job := range jobs {
		if api.IsJobRunning(job.Status) && (isPushPhaseJob(job) || isEvaluateJob(job) || isUpdateEvaluateJob(job)) {
			return VersionStatus_RUNNING // PUSHING, EVALUATING, UPDATING_EVALUATION
		}
	}

	dataReady := hasFinishedEvaluateStep(jobs, explorePopulationsStepId)
	hasFinishedEvaluate := false
	for _, job := range jobs {
		if isEvaluateLikeJob(job) && job.Status == tensorleapapi.JOBSTATUS_FINISHED {
			hasFinishedEvaluate = true
		}
	}
	// A stop or kill counts as a failure only when no evaluate ever finished.
	stoppedWithoutData := func(status tensorleapapi.JobStatus) bool {
		return status == tensorleapapi.JOBSTATUS_STOPPED ||
			(status == tensorleapapi.JOBSTATUS_TERMINATED && !hasFinishedEvaluate)
	}

	if latest := latestJob(jobs, isUpdateEvaluateJob); latest != nil {
		switch {
		case dataReady:
			return VersionStatus_FINISHED // UPDATE_EVALUATION_SUCCESS, UPDATE_EVALUATION_INCOMPLETE
		case latest.Status == tensorleapapi.JOBSTATUS_FAILED || stoppedWithoutData(latest.Status):
			return VersionStatus_FAILED // UPDATE_EVALUATION_FAILED
		case latest.Status == tensorleapapi.JOBSTATUS_FINISHED:
			return VersionStatus_FINISHED // UPDATE_EVALUATION_SUCCESS
		}
	}

	if latest := latestJob(jobs, isEvaluateJob); latest != nil {
		switch {
		case dataReady:
			return VersionStatus_FINISHED // EVALUATED, EVALUATION_INCOMPLETE
		case latest.Status == tensorleapapi.JOBSTATUS_FAILED || stoppedWithoutData(latest.Status):
			return VersionStatus_FAILED // EVALUATION_INCOMPLETE_FAILED, EVALUATION_STOPPED
		case latest.Status == tensorleapapi.JOBSTATUS_FINISHED:
			return VersionStatus_FINISHED // EVALUATED
		}
	}

	if hasOwnEvalData(version) {
		return VersionStatus_FINISHED // EVALUATED
	}

	if latestPush := latestJob(jobs, isPushPhaseJob); latestPush != nil &&
		(api.IsJobFailed(latestPush.Status) || hasValidateAssetsErrors(version.GraphValidationData)) {
		return VersionStatus_FAILED // PUSH_FAILED
	}

	if version.GetCodeSnapshotId() != "" || version.GetModelId() != "" {
		return VersionStatus_FINISHED // PUSHED, PUSHED_OVERRIDE
	}
	return VersionStatus_RUNNING // PUSHING
}

func jobSubType(job tensorleapapi.Job) tensorleapapi.JobSubType {
	if job.SubType == nil {
		return ""
	}
	return *job.SubType
}

// A push is one Push job, or Code Parse + Import Model on older versions.
func isPushPhaseJob(job tensorleapapi.Job) bool {
	switch jobSubType(job) {
	case tensorleapapi.JOBSUBTYPE_PUSH, tensorleapapi.JOBSUBTYPE_IMPORT_MODEL, tensorleapapi.JOBSUBTYPE_CODE_PARSE:
		return true
	}
	return false
}

func isEvaluateJob(job tensorleapapi.Job) bool {
	return jobSubType(job) == tensorleapapi.JOBSUBTYPE_EVALUATE
}

func isUpdateEvaluateJob(job tensorleapapi.Job) bool {
	sub := jobSubType(job)
	// "Update Evaluate Artifact" is an older name of the same job; the UI accepts both.
	return sub == tensorleapapi.JOBSUBTYPE_UPDATE_EVALUATE || sub == "Update Evaluate Artifact"
}

func isEvaluateLikeJob(job tensorleapapi.Job) bool {
	return isEvaluateJob(job) || isUpdateEvaluateJob(job)
}

// latestJob returns the most recently created matching job, the first one on a tie.
func latestJob(jobs []tensorleapapi.Job, match func(tensorleapapi.Job) bool) *tensorleapapi.Job {
	var latest *tensorleapapi.Job
	for i := range jobs {
		if match(jobs[i]) && (latest == nil || jobs[i].CreatedAt.After(latest.CreatedAt)) {
			latest = &jobs[i]
		}
	}
	return latest
}

// hasFinishedEvaluateStep reports whether any evaluate or update-evaluate job
// finished (or skipped) the step, even if the job itself failed later.
func hasFinishedEvaluateStep(jobs []tensorleapapi.Job, stepId string) bool {
	for _, job := range jobs {
		if !isEvaluateLikeJob(job) || job.EventsSnapshot == nil {
			continue
		}
		for _, event := range job.EventsSnapshot.Events {
			if event.Id == stepId &&
				(event.Status == tensorleapapi.STATUSENUM_FINISHED || event.Status == tensorleapapi.STATUSENUM_SKIPPED) {
				return true
			}
		}
	}
	return false
}

// hasValidateAssetsErrors mirrors web-ui's extractValidateAssetsErrors(...).length > 0.
func hasValidateAssetsErrors(data *tensorleapapi.GraphValidatorData) bool {
	if data == nil {
		return false
	}
	if data.GetGeneralError() != "" {
		return true
	}
	for _, nodes := range [][]tensorleapapi.ValidatedNode{
		data.Inputs, data.GroundTruths, data.PredictionTypes, data.Visualizers, data.Metrics, data.Metadata,
	} {
		for _, node := range nodes {
			if node.Error != nil {
				return true
			}
		}
	}
	for _, node := range data.Losses {
		if node.Error != nil {
			return true
		}
	}
	return false
}
