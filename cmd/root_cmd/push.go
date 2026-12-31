package root_cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tensorleap/leap-cli/pkg/analytics"
	"github.com/tensorleap/leap-cli/pkg/api"
	"github.com/tensorleap/leap-cli/pkg/auth"
	"github.com/tensorleap/leap-cli/pkg/code"
	"github.com/tensorleap/leap-cli/pkg/hint"
	"github.com/tensorleap/leap-cli/pkg/log"
	"github.com/tensorleap/leap-cli/pkg/model"
	"github.com/tensorleap/leap-cli/pkg/project"
	"github.com/tensorleap/leap-cli/pkg/secret"
	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
	"github.com/tensorleap/leap-cli/pkg/workspace"
	"golang.org/x/term"
)

type pushInputs struct {
	// projectName targets a project explicitly by name, instead of the
	// projectId recorded in leap.yaml. A per-invocation override: leap.yaml is
	// left untouched, so a scripted push can aim anywhere without dirtying the
	// workspace's sticky default.
	projectName         string
	secretId            string
	modelVersionName    string
	codeVersionMessage  string
	modelType           string
	modelPath           string
	branch              string
	pythonVersion       string
	runEval             bool
	transformInput      bool
	noWait              bool
	batch               string
	overwriteVersionRef string
	updateParts         []string
	// noVisualization opts out of the visualize_samples step in the engine
	// when evaluating. Only meaningful alongside --eval / -u, since those
	// are the paths that dispatch an evaluate job.
	noVisualization bool
	// yes acknowledges pre-push warnings (e.g. the latest version having
	// insight-settings overrides) without prompting.
	yes bool
}

type pushState struct {
	ctx              context.Context
	inputs           *pushInputs
	workspaceConfig  *workspace.WorkspaceConfig
	project          *tensorleapapi.Project
	isOverwrite      bool
	overwriteVersion *model.VersionInfo
	properties       map[string]interface{}
	noLicense        bool
}

func NewPushCmd() *cobra.Command {
	in := &pushInputs{}

	cmd := &cobra.Command{
		Use:   "push",
		Short: "Push new or overwrite model version",
		Long: `Push new or overwrite model version into a project with its code integration.

Examples:
  # Push a new version (interactive — prompts for name and model file)
  leap push

  # Push and run evaluation after
  leap push -e

  # Push a new version non-interactively
  leap push -n my-model -m ./model.onnx

  # Push into a specific project by name, ignoring leap.yaml's projectId
  leap push --project-name "My Project" -n my-model -m ./model.onnx

  # Overwrite an existing version by id, then prompt for what changed
  leap push -o 6a16a0cf -e

  # Overwrite by name — picker opens if the name is ambiguous
  leap push -o my-model -e

  # Overwrite + name what changed (implies --eval; skips the prompt)
  leap push -o my-model -u viz
  leap push -o my-model -u metric_config
  leap push -o my-model -u metric          # triggers a full re-evaluation
  leap push -o my-model -u foundation      # fill missing foundation-model embeddings (GPU evaluation)
  leap push -o my-model -u samples -u foundation  # evaluate new samples and embed them in one job

  # Refresh multiple artifacts in one run
  leap push -o my-model -u visualization -u metric_config

  # Push + evaluate without running the visualizations step (faster — no dashboard samples)
  leap push -e --novis

  # Fire-and-forget: return as soon as the push starts and let the server run the
  # evaluation when it finishes. Prompts for anything missing, just like a plain push.
  leap push -e --no-wait
  leap run info <jobId>            # status, and the chained evaluate's job id

  # The same, fully specified — required when stdin isn't a terminal (CI, agents)
  leap push -e --no-wait -b 64 -m ./model.onnx -n my-model
`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPush(cmd.Context(), in)
		},
	}

	cmd.Flags().StringVar(&in.projectName, "project-name", "", "Name of the project to push into, instead of the projectId in leap.yaml (leap.yaml is left unchanged; 'leap projects list' shows the names)")
	cmd.Flags().StringVarP(&in.modelVersionName, "name", "n", "", "Model version name (targets a new version; skips the overwrite prompt)")
	cmd.Flags().StringVar(&in.modelType, "type", "", "Type is the type of the model file [ONNX]")
	cmd.Flags().StringVar(&in.branch, "branch", "", "Name of the branch [OPTIONAL]")
	cmd.Flags().StringVar(&in.secretId, "secretId", "", "Secret id")
	cmd.Flags().BoolVar(&in.transformInput, "transform-input", false, "Transpose the input data to channel-last format")
	cmd.Flags().BoolVar(&in.noWait, "no-wait", false, "Do not wait for push to complete. With --eval the server runs the evaluation itself once the push finishes; follow it with 'leap run info <jobId>'")
	cmd.Flags().StringVarP(&in.modelPath, "model-path", "m", "", "Path to the model file (.onnx; for an ONNX model with external weight data, a .tar/.tar.gz holding the .onnx and its data files)")
	cmd.Flags().BoolVarP(&in.runEval, "eval", "e", false, "Run evaluation on the model after push completes")
	cmd.Flags().StringVarP(&in.batch, "batch", "b", "", "Batch size for evaluation: a number or 'latest' (requires --eval; if omitted, prompts with the latest as default — and is required when stdin is not a terminal)")
	cmd.Flags().StringVarP(&in.overwriteVersionRef, "overwrite", "o", "", "Overwrite an existing version (id, or name — picker shown if name is ambiguous)")
	cmd.Flags().StringVar(&in.overwriteVersionRef, "overwrite-version", "", "")
	_ = cmd.Flags().MarkDeprecated("overwrite-version", "use --overwrite (-o) instead")
	cmd.Flags().StringSliceVarP(&in.updateParts, "update", "u", nil, "What changed in the code on overwrite (repeatable; implies --eval; skips the prompt). Values: metadata, metric, metric_config, visualization (viz), samples, foundation. metric triggers a full re-evaluation; samples evaluates only the newly added samples with your model (it does not compute their foundation-model embeddings); foundation computes the foundation-model embeddings for every sample that doesn't have them yet, old and new, and needs a GPU evaluation. Pass both (-u samples -u foundation) to do both in one job.")
	cmd.Flags().BoolVar(&in.noVisualization, "novis", false, "Skip the visualize_samples step on the subsequent evaluate (requires --eval / -u)")
	cmd.Flags().BoolVar(&in.yes, "yes", false, "Acknowledge pre-push warnings and proceed without prompting")
	return cmd
}

func runPush(cmdCtx context.Context, in *pushInputs) error {
	if err := validatePushInputs(in, term.IsTerminal(int(os.Stdin.Fd()))); err != nil {
		return err
	}

	ctx, _, err := auth.RequireAuth(cmdCtx)
	if err != nil {
		return err
	}

	s, err := newPushState(ctx, in)
	if err != nil {
		return err
	}
	s.skipEvalWithoutLicense(serverHasNoLicense(ctx))

	// before the code is bundled, so the buffered events never travel with it (the bundle skips .tensorleap anyway).
	// "." is the project folder: push reads leap.yaml and bundles from the working directory only.
	analytics.SendPendingEvents(ctx, ".")
	analytics.SendEvent(analytics.EventCliProjectsPushStarted, s.properties)

	if err := s.confirmInsightsSettingsOverrides(); err != nil {
		return err
	}

	if err := s.resolveOverwriteTarget(); err != nil {
		return err
	}
	if err := s.collectModelTypeAndName(); err != nil {
		return err
	}
	if err := s.syncBranchSecretAndPython(); err != nil {
		return err
	}

	dispatch, err := s.resolveEvalPlan()
	if err != nil {
		return err
	}

	versionId, codeSnapshotCid, codePushed, err := s.runPushFlow(dispatch)
	if err != nil {
		return err
	}

	s.sendSuccessEvent(versionId, codeSnapshotCid, codePushed)

	err = s.triggerEvaluate(versionId, dispatch)
	if s.noLicense && err == nil {
		log.Warn(noLicenseAfterPush)
	}
	if s.inputs.runEval {
		showReportHint(os.Stdout, err, api.GetBaseUrlFromContext(s.ctx), s.project.GetName())
	}
	return err
}

const noLicenseBeforePush = "This server has no active license. The push will go through, but no evaluation will start until a license is applied: `leap auth license -t <token>` (with no flags it applies the license saved on this machine)."
const noLicenseAfterPush = "No evaluation was started, because this server has no active license. Apply one with `leap auth license -t <token>`, then evaluate the version from the UI or push again with --eval."

// serverHasNoLicense asks the server; tests replace it. A server that cannot be asked is treated as licensed,
// and refuses whatever its license does not allow.
var serverHasNoLicense = func(ctx context.Context) bool {
	info, _, err := api.ApiClient.GetEnvironmentInfo(ctx).Execute()
	return err == nil && auth.NoActiveLicense(info)
}

// skipEvalWithoutLicense turns the evaluation off before anything is asked or sent: the server would refuse it,
// after the push when the CLI starts it, or unseen when --no-wait chains it to the push job
func (s *pushState) skipEvalWithoutLicense(noLicense bool) {
	if !noLicense {
		return
	}
	s.noLicense = true
	s.inputs.runEval = false
	s.properties["no_active_license"] = true
	log.Warn(noLicenseBeforePush)
}

// showReportHint suggests the analysis report once the push succeeded as far as this run can see: with
// --no-wait, the server accepted the push job; otherwise the push finished. A push that errors or is rejected
// gets here with err, or returns earlier, and Ctrl+C ends the process first, so in all three the hint stays due.
func showReportHint(w io.Writer, err error, uiUrl, project string) {
	if err == nil {
		hint.Show(w, "When the evaluation finishes", hint.Report, hint.Results(uiUrl), project)
	}
}

// runPushFlow pushes the version and returns its id and code-snapshot id.
// A new model goes through the combined push job (code parse + model import in
// one). Overwriting a version that already has a model goes through the
// override-push job (re-parse code + re-validate the existing model, no upload).
func (s *pushState) runPushFlow(dispatch evalDispatch) (versionId, codeSnapshotCid string, codePushed bool, err error) {
	if s.needsNewModel() {
		return s.runCombinedPush(dispatch)
	}
	return s.runOverridePush(dispatch)
}

func (s *pushState) runOverridePush(dispatch evalDispatch) (versionId, codeSnapshotCid string, codePushed bool, err error) {
	in := s.inputs

	closeBundle, tarGzFile, err := code.BundleCodeIntoTempFile(".", s.workspaceConfig)
	if err != nil {
		return "", "", false, s.fail("bundle_code", err)
	}
	defer closeBundle()

	fileStat, err := tarGzFile.Stat()
	if err != nil {
		return "", "", false, s.fail("bundle_code", fmt.Errorf("failed to get file stat: %w", err))
	}

	pushResp, err := code.PushOverride(
		s.ctx, tarGzFile, fileStat.Size(),
		s.workspaceConfig.EntryFile, in.secretId, in.pythonVersion,
		s.projectId(), in.branch, s.overwriteVersion.VersionId,
		code.GitOriginURL("."),
		s.chainedEvaluateRequest(dispatch),
	)
	if err != nil {
		return "", "", false, s.fail("push_override", err)
	}

	s.properties["code_snapshot_id"] = pushResp.CodeSnapshot.Cid
	s.properties["version_id"] = pushResp.VersionId
	s.properties["job_id"] = pushResp.JobId

	if in.noWait {
		s.printNoWaitSummary(pushResp, dispatch)
		return pushResp.VersionId, pushResp.CodeSnapshot.Cid, true, nil
	}

	if err := model.WaitForPushJob(s.ctx, s.projectId(), pushResp.VersionId, pushResp.JobId); err != nil {
		return pushResp.VersionId, pushResp.CodeSnapshot.Cid, true, s.fail("push_job", err)
	}
	return pushResp.VersionId, pushResp.CodeSnapshot.Cid, true, nil
}

func (s *pushState) runCombinedPush(dispatch evalDispatch) (versionId, codeSnapshotCid string, codePushed bool, err error) {
	in := s.inputs

	closeBundle, tarGzFile, err := code.BundleCodeIntoTempFile(".", s.workspaceConfig)
	if err != nil {
		return "", "", false, s.fail("bundle_code", err)
	}
	defer closeBundle()

	modelInfo, err := model.PrepareImportModelFromFilePath(s.ctx, s.projectId(), in.modelPath, in.transformInput, in.modelType)
	if err != nil {
		return "", "", false, s.fail("prepare_model", err)
	}

	fileStat, err := tarGzFile.Stat()
	if err != nil {
		return "", "", false, s.fail("bundle_code", fmt.Errorf("failed to get file stat: %w", err))
	}

	overwriteVersionId := ""
	if s.overwriteVersion != nil {
		overwriteVersionId = s.overwriteVersion.VersionId
	}

	pushResp, err := code.PushCodeAndModel(
		s.ctx, tarGzFile, fileStat.Size(),
		s.workspaceConfig.EntryFile, in.secretId, in.pythonVersion,
		in.modelVersionName, s.projectId(), in.branch, overwriteVersionId,
		code.GitOriginURL("."),
		*modelInfo,
		s.chainedEvaluateRequest(dispatch),
	)
	if err != nil {
		return "", "", false, s.fail("push", err)
	}

	s.properties["code_snapshot_id"] = pushResp.CodeSnapshot.Cid
	s.properties["version_id"] = pushResp.VersionId
	s.properties["job_id"] = pushResp.JobId

	if in.noWait {
		s.printNoWaitSummary(pushResp, dispatch)
		return pushResp.VersionId, pushResp.CodeSnapshot.Cid, true, nil
	}

	if err := s.waitForModelPush(pushResp.VersionId, pushResp.JobId); err != nil {
		return pushResp.VersionId, pushResp.CodeSnapshot.Cid, true, s.fail("push_job", err)
	}
	return pushResp.VersionId, pushResp.CodeSnapshot.Cid, true, nil
}

// waitForPushJob is model.WaitForPushJob; tests replace it to finish or fail a push without a server
var waitForPushJob = model.WaitForPushJob

// waitForModelPush waits for a push that uploaded a model file. When the push finished, the file is
// remembered in .tensorleap/state.json so the next picker highlights it. A failed push, or one not waited
// for (--no-wait), leaves the remembered file as it was: it may be the file that doesn't work.
func (s *pushState) waitForModelPush(versionId, jobId string) error {
	if err := waitForPushJob(s.ctx, s.projectId(), versionId, jobId); err != nil {
		return err
	}
	// "." is the project folder, as for the bundle
	if err := workspace.SaveLastPushedModelPath(".", s.inputs.modelPath); err != nil {
		log.Warnf("Couldn't remember the model file for the next push: %v", err)
	}
	return nil
}

// wantsNewVersion reports whether the flags express an explicit intent to push a
// new version rather than overwrite one. -n (name) is that signal: with no
// --overwrite target, naming a version means create it (EN-2462).
func wantsNewVersion(in *pushInputs) bool {
	return in.overwriteVersionRef == "" && in.modelVersionName != ""
}

// validatePushInputs rejects flag combinations that cannot work. `interactive`
// says whether stdin is a terminal: everything the push needs is collected
// before the push job is created — while the user is still watching, even under
// --no-wait — so a missing value is only fatal when there is nobody to ask.
func validatePushInputs(in *pushInputs, interactive bool) error {
	if err := model.ValidateOnnxModel(in.modelType, in.modelPath); err != nil {
		return err
	}
	// --update implies --eval; resolve it first so every check below sees the
	// final runEval state (checking --batch earlier rejected valid `-u --batch`).
	if len(in.updateParts) > 0 && !in.runEval {
		in.runEval = true
	}
	// A CI-supplied value can arrive padded, so trim it. Reject a flag that was
	// passed but says nothing rather than silently falling back to leap.yaml.
	if in.projectName != "" {
		if in.projectName = strings.TrimSpace(in.projectName); in.projectName == "" {
			return fmt.Errorf("--project-name cannot be empty")
		}
	}
	if in.batch != "" && !in.runEval {
		return fmt.Errorf("--batch requires --eval")
	}
	if in.noVisualization && !in.runEval {
		return fmt.Errorf("--novis requires --eval (-e) or --update (-u)")
	}

	if in.noWait && in.runEval {
		// Not a prompting problem: the server only knows how to chain a full
		// evaluate, so there is no answer the user could give that would help.
		if len(in.updateParts) > 0 {
			return fmt.Errorf("--update (-u) cannot be combined with --no-wait: update-evaluate is not chained server-side; drop --no-wait")
		}
		// Headless, so the prompts below would have nobody to answer them.
		// Fail with the flag to pass rather than letting a survey error escape.
		if !interactive {
			if in.batch == "" {
				return fmt.Errorf("--eval with --no-wait requires --batch when stdin is not a terminal (a positive integer, or 'latest' to reuse the project's last batch size)")
			}
			if in.modelPath == "" && in.overwriteVersionRef == "" {
				return fmt.Errorf("--eval with --no-wait requires --model-path (-m) or --overwrite (-o) when stdin is not a terminal")
			}
		}
	}
	return nil
}

// chainRequested reports whether the server should run the evaluation itself
// once the push job finishes. Both the decision to send evaluateOnSuccess and
// the decision to skip the local dispatch read this one predicate — keeping
// them in sync is what stops the evaluate being dispatched twice.
func (s *pushState) chainRequested() bool {
	return s.inputs.noWait && s.inputs.runEval
}

// chainedEvaluateRequest builds the server-side evaluate instruction, or nil
// when the CLI is dispatching the evaluation itself.
func (s *pushState) chainedEvaluateRequest(dispatch evalDispatch) *tensorleapapi.ChainedEvaluateRequest {
	if !s.chainRequested() {
		return nil
	}
	req := tensorleapapi.NewChainedEvaluateRequest(float64(dispatch.batchSize))
	if dispatch.noVisualization {
		req.SetNoVisualization(true)
	}
	return req
}

func newPushState(ctx context.Context, in *pushInputs) (*pushState, error) {
	properties := map[string]interface{}{
		"project_name":          in.projectName,
		"secret_id":             in.secretId,
		"model_version_name":    in.modelVersionName,
		"code_version_message":  in.codeVersionMessage,
		"model_type":            in.modelType,
		"branch":                in.branch,
		"transform_input":       in.transformInput,
		"no_wait":               in.noWait,
		"python_version":        in.pythonVersion,
		"model_path":            in.modelPath,
		"overwrite_version_ref": in.overwriteVersionRef,
		"update_parts":          in.updateParts,
		"no_visualization":      in.noVisualization,
	}
	s := &pushState{ctx: ctx, inputs: in, properties: properties}

	workspaceConfig, err := workspace.GetWorkspaceConfig()
	if err != nil {
		return nil, s.fail("get_workspace_config", err)
	}
	s.workspaceConfig = workspaceConfig

	currentProject, err := s.resolveProject()
	if err != nil {
		return nil, err
	}
	s.project = currentProject

	return s, nil
}

// resolveProject picks the project to push into: the one named by
// --project-name, or else the workspace's projectId (resolved and refreshed as
// before, prompting when it is missing or stale).
func (s *pushState) resolveProject() (*tensorleapapi.Project, error) {
	if s.inputs.projectName == "" {
		currentProject, err := project.SyncProjectIdToWorkspaceConfig(s.ctx, s.workspaceConfig)
		if err != nil {
			return nil, s.fail("sync_project", err)
		}
		return currentProject, nil
	}
	named, err := project.GetProjectByName(s.ctx, s.inputs.projectName)
	if err != nil {
		return nil, s.fail("resolve_project_name", err)
	}
	log.Infof("Pushing into project %q (id %s)", named.GetName(), named.GetCid())
	return named, nil
}

func (s *pushState) fail(stage string, err error) error {
	s.properties["error"] = err.Error()
	s.properties["stage"] = stage
	analytics.SendEvent(analytics.EventCliProjectsPushFailed, s.properties)
	return err
}

func (s *pushState) projectId() string {
	return s.project.GetCid()
}

func (s *pushState) resolveOverwriteTarget() error {
	in := s.inputs
	if in.overwriteVersionRef != "" {
		info, err := model.ResolveVersionInfoFromRef(s.ctx, s.projectId(), in.overwriteVersionRef)
		if err != nil {
			return err
		}
		model.PrintResolvedOverwriteTarget(in.overwriteVersionRef, info)
		s.overwriteVersion = info
		s.isOverwrite = info.HasModel || info.HasUploadedModel
		if !s.isOverwrite && in.modelPath == "" {
			return fmt.Errorf("version %q has no model; set --model-path (-m)", in.overwriteVersionRef)
		}
	} else if wantsNewVersion(in) {
		// -n signals intent to create a new version (EN-2462): don't offer the
		// overwrite path, just collect the model file if it wasn't given.
		if in.modelPath == "" {
			chosenPath, err := model.AskUserForModelPath(s.ctx)
			if err != nil {
				return err
			}
			in.modelPath = chosenPath
		}
	} else if in.modelPath == "" {
		isOverwrite, info, chosenPath, err := model.AskUserForModelPathOrOverwrite(s.ctx, s.projectId(), &in.modelVersionName)
		if err != nil {
			return err
		}
		s.isOverwrite = isOverwrite
		s.overwriteVersion = info
		in.modelPath = chosenPath
	}

	s.properties["is_overwrite"] = s.isOverwrite
	if s.overwriteVersion != nil {
		s.properties["version_id"] = s.overwriteVersion.VersionId
		s.properties["version_name"] = s.overwriteVersion.VersionName
		s.properties["version_has_model"] = s.overwriteVersion.HasModel
	}
	s.properties["model_path"] = in.modelPath
	return nil
}

// confirmInsightsSettingsOverrides warns when the project's latest version has
// insight-settings overrides — these are per-version and won't carry over to
// the version being pushed — and requires the user to acknowledge before the
// push proceeds (interactively, or via --yes).
func (s *pushState) confirmInsightsSettingsOverrides() error {
	latest, err := model.GetLatestProjectVersion(s.ctx, s.projectId())
	if err != nil {
		return s.fail("check_insights_overrides", err)
	}
	if latest == nil {
		return nil
	}

	overrides, err := model.GetInsightsSettingsOverrides(s.ctx, s.projectId(), latest.Cid)
	if err != nil {
		return s.fail("check_insights_overrides", err)
	}
	if !model.HasAnyInsightsOverride(overrides) {
		return nil
	}

	versionLabel := latest.Notes
	if versionLabel == "" {
		versionLabel = latest.Cid
	}

	log.Warnf("The latest version %q has customized insight settings which will not be applied to the version you're about to push.\nIf you wish to carry over these settings, please apply them to the code integration first and then re-run `leap push`.", versionLabel)
	if s.inputs.yes {
		log.Info("Proceeding — insight-settings override warning acknowledged via --yes.")
		return nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("the latest version has insight settings overrides that won't carry over to the new version; re-run with --yes to acknowledge and proceed")
	}

	fmt.Print("\nPress enter to continue with the push, or Ctrl+C to cancel: ")
	if _, err := bufio.NewReader(os.Stdin).ReadString('\n'); err != nil {
		return err
	}
	return nil
}

func (s *pushState) needsNewModel() bool {
	if !s.isOverwrite {
		return true
	}
	return !s.overwriteVersion.HasModel && !s.overwriteVersion.HasUploadedModel
}

func (s *pushState) collectModelTypeAndName() error {
	in := s.inputs
	if s.needsNewModel() {
		in.modelType = string(tensorleapapi.IMPORTMODELTYPE_ONNX)
	}
	if s.overwriteVersion == nil {
		defaultMessage := model.GetDefaultMessageFromModelPath(in.modelPath)
		if err := model.InitMessage(&in.modelVersionName, defaultMessage); err != nil {
			return s.fail("init_message", err)
		}
	} else {
		in.modelVersionName = s.overwriteVersion.VersionName
	}
	return nil
}

func (s *pushState) syncBranchSecretAndPython() error {
	in := s.inputs
	branch, err := code.SyncBranchFromFlagAndConfig(in.branch, s.workspaceConfig)
	if err != nil {
		return s.fail("sync_branch", err)
	}
	in.branch = branch

	secretId, err := secret.SyncSecretIdFromFlagAndConfig(s.ctx, in.secretId, s.workspaceConfig)
	if err != nil {
		return s.fail("sync_secret", err)
	}
	in.secretId = secretId

	pythonVersion, err := code.SyncPythonVersionFromFlagAndConfig(s.ctx, in.pythonVersion, s.workspaceConfig)
	if err != nil {
		return s.fail("sync_python_version", err)
	}
	in.pythonVersion = pythonVersion
	return nil
}

type evalDispatch struct {
	batchSize         int
	updateActions     []tensorleapapi.UpdateAction
	runUpdateEvaluate bool
	persistOnly       bool
	// noVisualization mirrors the CLI --novis flag; threaded through to
	// the evaluate API call so the engine marks visualize_samples SKIPPED.
	// Only consulted on the RunEvaluate path — update-evaluate-artifact
	// has no visualization step to skip.
	noVisualization bool
}

func (s *pushState) resolveEvalPlan() (evalDispatch, error) {
	in := s.inputs
	if len(in.updateParts) > 0 && !s.isOverwrite {
		return evalDispatch{}, fmt.Errorf("--update (-u) only applies when overwriting an existing version (use --overwrite or choose overwrite in the prompt)")
	}

	// A chained run is always a full evaluate — the server has no update-evaluate
	// path — so skip the overwrite branch's "what do you want to update?"
	// multi-select. Say so when overwriting, where that prompt would otherwise
	// have appeared and its absence is a surprise.
	if s.chainRequested() {
		if s.isOverwrite {
			log.Info("Chained evaluation runs a full re-evaluate; drop --no-wait to choose what changed instead.")
		}
		batchSize, err := s.askOrDefaultBatchSize()
		return evalDispatch{batchSize: batchSize, noVisualization: in.noVisualization}, err
	}

	if !s.isOverwrite {
		// New version → a full evaluate. Offer to run it (default Yes).
		if !in.runEval {
			run, err := s.promptRunEvaluate(false)
			if err != nil {
				return evalDispatch{}, err
			}
			if !run {
				return evalDispatch{}, nil
			}
			in.runEval = true
		}
		batchSize, err := s.askOrDefaultBatchSize()
		return evalDispatch{batchSize: batchSize, noVisualization: in.noVisualization}, err
	}

	// Overwrite → ask what changed first; that decides whether the run would be
	// an update-evaluate or a full re-evaluate. Then offer to run it (default
	// Yes), labelling the prompt accordingly.
	plan, err := s.resolveOverwriteEvalPlan()
	if err != nil {
		return evalDispatch{}, err
	}

	// "Samples" exists only to evaluate the added samples: nothing to ask.
	if !in.runEval && !s.noLicense && model.PlanEvaluatesNewSamples(plan) {
		in.runEval = true
	}

	if !in.runEval {
		run, err := s.promptRunEvaluate(plan.Kind == model.EvaluatePlanUpdate)
		if err != nil {
			return evalDispatch{}, err
		}
		if !run {
			return evalDispatch{updateActions: plan.UpdateActions, persistOnly: true}, nil
		}
		in.runEval = true
	}

	if plan.Kind == model.EvaluatePlanReset {
		batchSize, err := s.askOrDefaultBatchSize()
		return evalDispatch{
			batchSize:       batchSize,
			updateActions:   plan.UpdateActions,
			noVisualization: in.noVisualization,
		}, err
	}
	return evalDispatch{updateActions: plan.UpdateActions, runUpdateEvaluate: true}, nil
}

// promptRunEvaluate offers to run evaluation after the push (default Yes) when
// the user didn't pass --eval (or -u, which implies it). isUpdateEvaluate picks
// the label ("update-evaluate" vs "evaluate"). Returns false without prompting
// when stdin isn't a terminal, so scripted/piped pushes keep the explicit
// --eval requirement.
func (s *pushState) promptRunEvaluate(isUpdateEvaluate bool) (bool, error) {
	if s.noLicense || !term.IsTerminal(int(os.Stdin.Fd())) {
		return false, nil
	}
	return model.AskRunEvaluate(isUpdateEvaluate)
}

func (s *pushState) resolveOverwriteEvalPlan() (model.EvaluatePlan, error) {
	if len(s.inputs.updateParts) == 0 && !s.canUpdateEvaluate() {
		log.Info("No evaluation data found in the override chain — running a fresh evaluate.")
		return model.EvaluatePlan{Kind: model.EvaluatePlanReset}, nil
	}
	plan, err := s.collectUserUpdatePlan()
	if err != nil {
		return model.EvaluatePlan{}, err
	}
	if plan.Kind == model.EvaluatePlanUpdate && !s.canUpdateEvaluate() {
		log.Info("No evaluation data found in the override chain — running a fresh evaluate.")
		return model.EvaluatePlan{Kind: model.EvaluatePlanReset, UpdateActions: plan.UpdateActions}, nil
	}
	return plan, nil
}

func (s *pushState) collectUserUpdatePlan() (model.EvaluatePlan, error) {
	if len(s.inputs.updateParts) > 0 {
		parsed, err := model.ParseUpdateActionsFromFlags(s.inputs.updateParts)
		if err != nil {
			return model.EvaluatePlan{}, err
		}
		return model.PlanFromUpdateActions(parsed), nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return model.EvaluatePlan{}, fmt.Errorf("this version was evaluated before, and there is no terminal to ask what changed: name it with -u (for example -u visualization; values in leap push --help), or add --no-wait for a full re-evaluate")
	}
	plan, err := model.AskForEvaluatePlan()
	if err != nil {
		return model.EvaluatePlan{}, fmt.Errorf("failed to get update plan: %w", err)
	}
	return plan, nil
}

var hasEvaluatedAncestorOrSelf = model.HasEvaluatedAncestorOrSelf

func (s *pushState) canUpdateEvaluate() bool {
	hasEvalData, err := hasEvaluatedAncestorOrSelf(s.ctx, s.projectId(), s.overwriteVersion.VersionId)
	if err != nil {
		log.Warnf("failed to check evaluation data for override chain: %v", err)
		return true
	}
	return hasEvalData
}

func (s *pushState) askOrDefaultBatchSize() (int, error) {
	raw := strings.TrimSpace(s.inputs.batch)
	if raw != "" && !strings.EqualFold(raw, "latest") {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("--batch expects a positive integer or 'latest', got %q", s.inputs.batch)
		}
		return n, nil
	}
	latestBatchSize, err := model.GetLatestEvaluateBatchSize(s.ctx, s.projectId())
	if err != nil {
		log.Warnf("failed to get latest evaluate batch size: %v", err)
	}
	if strings.EqualFold(raw, "latest") {
		if latestBatchSize <= 0 {
			return 0, fmt.Errorf("--batch latest: no previous evaluation found in this project; pass an explicit batch size")
		}
		return latestBatchSize, nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		if latestBatchSize > 0 {
			return latestBatchSize, nil
		}
		return model.DEFAULT_BATCH_SIZE, nil
	}
	chosen, err := model.AskForBatchSize(latestBatchSize)
	if err != nil {
		return 0, fmt.Errorf("failed to get batch size: %w", err)
	}
	return chosen, nil
}

// printNoWaitSummary reports the ids a --no-wait caller needs to follow the run
// without a second lookup. Kept stable and line-oriented: this is the handoff
// point for CI and for agents driving the CLI.
func (s *pushState) printNoWaitSummary(pushResp *tensorleapapi.PushResponse, dispatch evalDispatch) {
	log.Info("Starting push job. JobId: ", pushResp.JobId)
	log.Infof("  versionId: %s", pushResp.VersionId)
	log.Infof("  projectId: %s", s.projectId())
	if s.chainRequested() {
		log.Infof("  chained evaluate: requested (batch size %d)", dispatch.batchSize)
	}
	log.Infof("Track it with: leap run info %s", pushResp.JobId)
}

func (s *pushState) sendSuccessEvent(versionId, codeSnapshotCid string, codePushed bool) {
	in := s.inputs
	s.properties["code_snapshot_id"] = codeSnapshotCid
	s.properties["version_id"] = versionId
	s.properties["project_id"] = s.projectId()
	s.properties["final_secret_id"] = in.secretId
	s.properties["final_python_version"] = in.pythonVersion
	s.properties["final_model_type"] = in.modelType
	s.properties["final_transform_input"] = in.transformInput
	s.properties["final_wait"] = !in.noWait
	s.properties["code_pushed"] = codePushed
	analytics.SendEvent(analytics.EventCliProjectsPushSuccess, s.properties)
}

func (s *pushState) triggerEvaluate(versionId string, dispatch evalDispatch) error {
	// The server was asked to run the evaluation when the push job finishes;
	// dispatching here too would start a second one immediately — against a
	// version whose push hasn't parsed the code yet — and that doomed job would
	// then block the chained one via the active-evaluate check.
	if s.chainRequested() {
		return nil
	}
	if dispatch.persistOnly {
		if len(dispatch.updateActions) == 0 {
			return nil
		}
		return model.PersistUpdateActions(s.ctx, s.projectId(), versionId, dispatch.updateActions)
	}
	if !s.inputs.runEval {
		return nil
	}
	if dispatch.runUpdateEvaluate {
		if err := model.RunUpdateEvaluateArtifact(s.ctx, s.projectId(), versionId, dispatch.updateActions); err != nil {
			return fmt.Errorf("failed to run update evaluate: %w", err)
		}
		return nil
	}
	if err := model.RunEvaluate(s.ctx, s.projectId(), versionId, dispatch.batchSize, dispatch.noVisualization); err != nil {
		return fmt.Errorf("failed to run evaluation: %w", err)
	}
	return nil
}
