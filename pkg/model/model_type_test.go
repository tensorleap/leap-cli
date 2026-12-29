package model

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func writeArchive(t *testing.T, name string, gz bool, members ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	f, err := os.Create(p)
	assert.NoError(t, err)
	var w io.Writer = f
	var gzw *gzip.Writer
	if gz {
		gzw = gzip.NewWriter(f)
		w = gzw
	}
	tw := tar.NewWriter(w)
	for _, m := range members {
		body := []byte("x")
		assert.NoError(t, tw.WriteHeader(&tar.Header{Name: m, Mode: 0o644, Size: int64(len(body))}))
		_, err := tw.Write(body)
		assert.NoError(t, err)
	}
	assert.NoError(t, tw.Close())
	if gzw != nil {
		assert.NoError(t, gzw.Close())
	}
	assert.NoError(t, f.Close())
	return p
}

func TestValidateOnnxModel_Type(t *testing.T) {
	for _, modelType := range []string{"", "ONNX", "onnx"} {
		assert.NoError(t, ValidateOnnxModel(modelType, "model.onnx"), modelType)
		assert.NoError(t, ValidateOnnxModel(modelType, ""), modelType)
	}
	for _, modelType := range []string{"H5_TF2", "JSON_TF2", "PB_TF2", "other"} {
		assert.ErrorContains(t, ValidateOnnxModel(modelType, "model.onnx"), onlyOnnxModelsMessage, modelType)
		assert.ErrorContains(t, ValidateOnnxModel(modelType, ""), onlyOnnxModelsMessage, modelType)
	}
}

func TestValidateOnnxModel_PlainFiles(t *testing.T) {
	assert.NoError(t, ValidateOnnxModel("", "m/model.ONNX"))
	for _, p := range []string{"model.h5", "model.H5", "model.keras", "model.json", "model.pb", "model.pt2", "model"} {
		assert.ErrorContains(t, ValidateOnnxModel("", p), onlyOnnxModelsMessage, p)
		// naming the type doesn't make the file an ONNX model
		assert.ErrorContains(t, ValidateOnnxModel("ONNX", p), onlyOnnxModelsMessage, p)
	}
}

func TestValidateOnnxModel_OnnxArchives(t *testing.T) {
	for _, tc := range []struct {
		name string
		gz   bool
	}{{"model.tar", false}, {"model.tar.gz", true}, {"model.tgz", true}} {
		p := writeArchive(t, tc.name, tc.gz, "._model.onnx", "model.onnx", "model.onnx.data")
		assert.NoError(t, ValidateOnnxModel("", p), tc.name)
	}
}

func TestValidateOnnxModel_OnnxInSubdirAfterData(t *testing.T) {
	p := writeArchive(t, "model.tar.gz", true, "big/model.onnx.data", "big/model.onnx")
	assert.NoError(t, ValidateOnnxModel("", p))
}

func TestValidateOnnxModel_ArchivesWithoutOnnx(t *testing.T) {
	for _, p := range []string{
		writeArchive(t, "saved.tar.gz", true, "export/saved_model.pb", "export/variables/variables.index"),
		writeArchive(t, "x.tar", false, "readme.txt"),
		writeArchive(t, "mac.tar", false, "._model.onnx"),
	} {
		assert.ErrorContains(t, ValidateOnnxModel("", p), onlyOnnxModelsMessage, p)
	}
}

func TestValidateOnnxModel_UnreadableArchives(t *testing.T) {
	assert.ErrorIs(t, ValidateOnnxModel("", filepath.Join(t.TempDir(), "missing.tar.gz")), os.ErrNotExist)

	corrupt := filepath.Join(t.TempDir(), "corrupt.tar.gz")
	assert.NoError(t, os.WriteFile(corrupt, []byte("\x1f\x8bnot gzip"), 0o644))
	assert.ErrorContains(t, ValidateOnnxModel("", corrupt), "failed to read the model archive")

	whole, err := os.ReadFile(writeArchive(t, "whole.tar", false, "model.onnx.data", "model.onnx"))
	assert.NoError(t, err)
	truncated := filepath.Join(t.TempDir(), "truncated.tar")
	// one member is a 512-byte header and a 512-byte body: cut inside the .onnx header
	assert.NoError(t, os.WriteFile(truncated, whole[:1024+100], 0o644))
	assert.ErrorContains(t, ValidateOnnxModel("", truncated), "failed to read the model archive")
}

func TestAskUserForModelPath_OffersAndAcceptsOnlyOnnx(t *testing.T) {
	prev := selectFile
	t.Cleanup(func() { selectFile = prev })

	for _, tc := range []struct {
		picked string
		ok     bool
	}{{"./model.onnx", true}, {"./models/model.h5", false}} {
		selectFile = func(allowedExt []string, _ string, _ []string, _ string) (string, error) {
			assert.Equal(t, []string{".onnx"}, allowedExt)
			return tc.picked, nil
		}
		got, err := AskUserForModelPath(context.Background())
		if tc.ok {
			assert.NoError(t, err)
			assert.Equal(t, tc.picked, got)
		} else {
			assert.ErrorContains(t, err, onlyOnnxModelsMessage)
			assert.Empty(t, got)
		}
	}
}
