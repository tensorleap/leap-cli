package server

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/leap-cli/pkg/log"
)

const nextStepsFile = "next-steps.txt"

func keepNextSteps(cmd *cobra.Command, steps func() error) error {
	var next bytes.Buffer
	out := cmd.OutOrStdout()
	cmd.SetOut(io.MultiWriter(out, &next))
	stop := log.CopyMessagesTo(&next)
	err := steps()
	stop()
	cmd.SetOut(out)

	path := filepath.Join(local.GetServerDataDir(), nextStepsFile)
	if serr := saveNextSteps(path, next.Bytes()); serr != nil {
		log.Warnf("Could not update %s, it may still hold the text of an earlier install or upgrade: %v", path, serr)
	}
	return err
}

func saveNextSteps(path string, text []byte) error {
	if len(text) > 0 {
		return local.WriteFileAtomic(path, text, 0o664)
	}
	if err := os.Remove(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
