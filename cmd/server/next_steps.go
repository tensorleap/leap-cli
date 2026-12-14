package server

import (
	"bytes"
	"io"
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
	if next.Len() == 0 {
		_ = os.Remove(path)
		return err
	}
	if werr := os.WriteFile(path, next.Bytes(), 0o644); werr != nil {
		log.VerboseLogger.Warnf("Could not save %s: %v", nextStepsFile, werr)
	}
	return err
}
