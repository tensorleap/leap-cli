package model

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/tensorleap/leap-cli/pkg/api"
	"github.com/tensorleap/leap-cli/pkg/local"
	"github.com/tensorleap/leap-cli/pkg/log"
	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
	"github.com/tensorleap/leap-cli/pkg/workspace"
)

const onlyOnnxModelsMessage = "Only ONNX models are supported. Export your model to ONNX and push again."

func GetDefaultMessageFromModelPath(filePath string) string {
	fileName := filepath.Base(filePath)
	return strings.TrimSuffix(fileName, filepath.Ext(fileName))
}

func InitMessage(msg *string, defaultMsg string) error {
	if len(*msg) > 0 {
		return nil
	}
	validate := func(val interface{}) error {
		str, ok := val.(string)
		if !ok {
			return fmt.Errorf("expected string, got %T", val)
		}
		str = strings.TrimSpace(str)
		if len(str) == 0 {
			return fmt.Errorf("message cannot be empty")
		}
		return nil
	}
	msgPrompt := &survey.Input{
		Message: "Enter model name",
		Help:    "This name will be displayed in the model version list",
		Default: defaultMsg,
	}
	err := survey.AskOne(msgPrompt, msg, survey.WithValidator(validate))
	if err != nil {
		return err
	}
	return nil
}

// ValidateOnnxModel rejects anything but an ONNX model: a .onnx file, or a tar archive holding one
// with its external weight data. Either argument may be empty when it wasn't given.
func ValidateOnnxModel(modelType, modelPath string) error {
	if modelType != "" && !strings.EqualFold(modelType, string(tensorleapapi.IMPORTMODELTYPE_ONNX)) {
		return fmt.Errorf("model type %s is not supported. %s", modelType, onlyOnnxModelsMessage)
	}
	if modelPath == "" {
		return nil
	}
	isOnnx, err := isOnnxModel(modelPath)
	if err != nil {
		return err
	}
	if !isOnnx {
		return fmt.Errorf("%s is not an ONNX model (a .onnx file, or a .tar/.tar.gz/.tgz holding one). %s", modelPath, onlyOnnxModelsMessage)
	}
	return nil
}

func isOnnxModel(modelPath string) (bool, error) {
	lower := strings.ToLower(modelPath)
	switch {
	case strings.HasSuffix(lower, ".onnx"):
		return true, nil
	case strings.HasSuffix(lower, ".tar"), strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return archiveHoldsOnnx(modelPath)
	}
	return false, nil
}

// archiveHoldsOnnx scans the archive's member names, stopping at the first .onnx.
func archiveHoldsOnnx(modelPath string) (bool, error) {
	f, err := os.Open(modelPath)
	if err != nil {
		return false, fmt.Errorf("failed to open the model archive: %w", err)
	}
	defer func() { _ = f.Close() }()

	br := bufio.NewReader(f)
	var r io.Reader = br
	if magic, err := br.Peek(2); err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
		gz, err := gzip.NewReader(br)
		if err != nil {
			return false, fmt.Errorf("failed to read the model archive %s: %w", modelPath, err)
		}
		defer func() { _ = gz.Close() }()
		r = gz
	}
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("failed to read the model archive %s: %w", modelPath, err)
		}
		base := path.Base(hdr.Name)
		if strings.HasPrefix(base, "._") {
			continue // macOS tar metadata
		}
		if strings.HasSuffix(strings.ToLower(base), ".onnx") {
			return true, nil
		}
	}
}

type VersionStatus string

const (
	VersionStatus_RUNNING  VersionStatus = "RUNNING"
	VersionStatus_FAILED   VersionStatus = "FAILED"
	VersionStatus_FINISHED VersionStatus = "FINISHED"
)

type VersionInfo struct {
	VersionId        string
	VersionName      string
	HasModel         bool
	HasUploadedModel bool
	Status           VersionStatus
}

func AskUserForModelPathOrOverwrite(ctx context.Context, projectId string, currentName *string) (isOverwrite bool, overwriteVersionInfo *VersionInfo, modelPath string, err error) {
	overwriteVersionInfo, err = AskUserForNewVersionOrSelectExistingVersion(ctx, projectId)
	if err != nil {
		return false, nil, "", err
	}
	if overwriteVersionInfo != nil {
		if overwriteVersionInfo.HasModel || overwriteVersionInfo.HasUploadedModel {
			return true, overwriteVersionInfo, "", nil
		}
		log.Warn("The selected version does not have a model, you will be asked for a model path to import")
		modelPath, err = AskUserForModelPath(ctx)
		if err != nil {
			return false, nil, "", err
		}
		return false, overwriteVersionInfo, modelPath, nil
	}
	if err = InitMessage(currentName, ""); err != nil {
		return false, nil, "", err
	}
	modelPath, err = AskUserForModelPath(ctx)
	if err != nil {
		return false, nil, "", err
	}
	return false, nil, modelPath, nil
}

func AskUserForNewVersionOrSelectExistingVersion(ctx context.Context, projectId string) (*VersionInfo, error) {

	versions, err := GetSlimActiveVersions(ctx, projectId)
	if err != nil {
		return nil, err
	}

	sort.SliceStable(versions, func(i, j int) bool {
		return versions[i].GetUpdatedAt().After(versions[j].GetUpdatedAt())
	})

	maxLengthOfVersionName := 0
	for _, version := range versions {
		if len(version.GetNotes()) > maxLengthOfVersionName {
			maxLengthOfVersionName = len(version.GetNotes())
		}
	}

	versionInfos := []VersionInfo{}
	options := []string{
		"Create new",
	}

	for _, version := range versions {
		status, hasModel, hasUploadedModel := CalcVersionStatus(&version)
		displayName := FormatVersionDisplayName(&version, status, maxLengthOfVersionName)
		options = append(options, displayName)

		versionInfos = append(versionInfos, VersionInfo{
			VersionId:        version.GetCid(),
			VersionName:      version.GetNotes(),
			HasModel:         hasModel,
			HasUploadedModel: hasUploadedModel,
			Status:           status,
		})
	}

	selectedIndex := 0
	hasOptions := len(options) > 1
	if hasOptions {
		prompt := &survey.Select{
			Message: "Push as new, or overwrite existing",
			Options: options,
			Default: selectedIndex,
		}
		err = survey.AskOne(prompt, &selectedIndex)
		if err != nil {
			return nil, err
		}
	}
	isCreateNew := selectedIndex == 0
	if isCreateNew {
		return nil, nil
	}
	return &versionInfos[selectedIndex-1], nil
}

func versionInfoFromSlim(version *tensorleapapi.SlimVersion) *VersionInfo {
	status, hasModel, hasUploadedModel := CalcVersionStatus(version)
	return &VersionInfo{
		VersionId:        version.GetCid(),
		VersionName:      version.GetNotes(),
		HasModel:         hasModel,
		HasUploadedModel: hasUploadedModel,
		Status:           status,
	}
}

func ResolveVersionInfoFromRef(ctx context.Context, projectId, versionRef string) (*VersionInfo, error) {
	versionRef = strings.TrimSpace(versionRef)
	if versionRef == "" {
		return nil, fmt.Errorf("version reference is empty")
	}
	allVersions, err := GetVersions(ctx, projectId)
	if err != nil {
		return nil, err
	}
	for i := range allVersions {
		v := &allVersions[i]
		if v.GetCid() == versionRef {
			return versionInfoFromSlim(v), nil
		}
	}
	var activeNameMatches []*tensorleapapi.SlimVersion
	for i := range allVersions {
		v := &allVersions[i]
		if v.GetIsActive() && v.GetNotes() == versionRef {
			activeNameMatches = append(activeNameMatches, v)
		}
	}
	switch len(activeNameMatches) {
	case 0:
		return nil, fmt.Errorf("no active version found for %q (use the version id from the UI or API)", versionRef)
	case 1:
		return versionInfoFromSlim(activeNameMatches[0]), nil
	default:
		return pickAmbiguousVersion(versionRef, activeNameMatches)
	}
}

func PrintResolvedOverwriteTarget(originalRef string, info *VersionInfo) {
	if info == nil {
		return
	}
	id := info.VersionId
	if len(id) > 8 {
		id = id[:8]
	}
	displayName := info.VersionName
	if displayName == "" {
		displayName = "(unnamed)"
	}
	if originalRef == info.VersionName || originalRef == info.VersionId {
		log.Infof("Overwriting %s (id %s)", displayName, id)
	} else {
		log.Infof("Overwriting %s (id %s, matched %q)", displayName, id, originalRef)
	}
}

func pickAmbiguousVersion(
	versionRef string,
	nameMatches []*tensorleapapi.SlimVersion,
) (*VersionInfo, error) {
	maxLen := 0
	for _, v := range nameMatches {
		if len(v.GetNotes()) > maxLen {
			maxLen = len(v.GetNotes())
		}
	}
	options := make([]string, len(nameMatches))
	infos := make([]VersionInfo, len(nameMatches))
	for i, v := range nameMatches {
		status, hasModel, hasUploadedModel := CalcVersionStatus(v)
		options[i] = FormatVersionDisplayName(v, status, maxLen)
		infos[i] = VersionInfo{
			VersionId:        v.GetCid(),
			VersionName:      v.GetNotes(),
			HasModel:         hasModel,
			HasUploadedModel: hasUploadedModel,
			Status:           status,
		}
	}

	idx := 0
	prompt := &survey.Select{
		Message: fmt.Sprintf("Multiple versions named %q — pick one", versionRef),
		Options: options,
		Default: idx,
	}
	if err := survey.AskOne(prompt, &idx); err != nil {
		// Non-TTY (script) or user-cancel — surface the candidate ids
		// so the caller can re-run with --overwrite <id>.
		ids := make([]string, 0, len(nameMatches))
		for _, v := range nameMatches {
			ids = append(ids, v.GetCid())
		}
		const maxList = 12
		if len(ids) > maxList {
			ids = append(ids[:maxList], "...")
		}
		return nil, fmt.Errorf("version name %q is not unique (%d matches); use --overwrite with a version id. Candidates: %s",
			versionRef, len(nameMatches), strings.Join(ids, ", "))
	}
	return &infos[idx], nil
}

// selectFile is local.SelectFile; tests replace it to pick a file without a terminal
var selectFile = local.SelectFile

// AskUserForModelPath opens the model file picker on the working directory, with the model of the last
// successful push from it highlighted first (when that file still exists)
func AskUserForModelPath(ctx context.Context) (modelPath string, err error) {
	allowedExt := []string{".onnx"}
	ignoredDirs := []string{".venv"}
	modelPath, err = selectFile(allowedExt, "Select model file", ignoredDirs, workspace.LastPushedModelPath("."))
	if err != nil {
		return "", err
	}
	// the picker also accepts a typed path, whatever its extension
	if err := ValidateOnnxModel("", modelPath); err != nil {
		return "", err
	}
	return modelPath, nil
}

func FormatVersionDisplayName(version *tensorleapapi.SlimVersion, status VersionStatus, maxLengthOfVersionName int) string {
	displayName := version.GetNotes()
	updateAt := api.FormatDateToLocalTime(version.GetUpdatedAt())

	if len(displayName) < maxLengthOfVersionName {
		displayName = displayName + strings.Repeat(" ", maxLengthOfVersionName-len(displayName))
	}

	prefixIcon := ""
	switch status {
	case VersionStatus_FAILED:
		prefixIcon = text.FgRed.Sprint("✖")
	case VersionStatus_RUNNING:
		prefixIcon = text.FgYellow.Sprint("▶")
	case VersionStatus_FINISHED:
		prefixIcon = text.FgGreen.Sprint("✔")
	}

	return fmt.Sprintf("%s %s %s", prefixIcon, displayName, updateAt)
}
