package local

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnterOnATypedPath(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"model.h5", "other.onnx", "resnet", "resnet.onnx"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("m"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ name, typed, want string }{
		{"existing file that isn't listed, not the highlighted one", "./model.h5", "./model.h5"},
		{"listed file", "./other.onnx", "other.onnx"},
		{"partial name takes the highlighted match", "./oth", "other.onnx"},
		{"a listed match wins over an unlisted file it extends", "./resnet", "resnet.onnx"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &FileSelectSession{CurrentDir: dir, AllowedExt: []string{".onnx"}, CachedDirs: map[string][]string{}, Filter: c.typed}
			s.UpdateOnFilter()
			s.HandleEnterKey()
			if s.SelectedPath == nil || *s.SelectedPath != c.want {
				t.Fatalf("typed %q: selected %v (error %q), want %q", c.typed, s.SelectedPath, s.ErrorMsg, c.want)
			}
		})
	}
}
