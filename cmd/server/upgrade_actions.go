package server

import (
	"context"
	"fmt"

	"github.com/tensorleap/leap-cli/pkg/api"
	"github.com/tensorleap/leap-cli/pkg/log"
	"github.com/tensorleap/leap-cli/pkg/releasenotes"
)

var fetchReleaseNotes = func(ctx context.Context) (string, error) {
	return releasenotes.Fetch(ctx, api.NewDefaultClient())
}

func upgradeActions(ctx context.Context, from, to string) string {
	if !releasenotes.IsUpgrade(from, to) {
		return ""
	}
	notes, err := fetchReleaseNotes(ctx)
	if err != nil {
		log.VerboseLogger.Warnf("Could not read the release notes: %v", err)
		return fmt.Sprintf("Upgrade actions for %s to %s were not checked: the release notes could not be read.\nRead them at %s\n",
			from, to, releasenotes.PageURL)
	}
	summary, _ := releasenotes.Between(releasenotes.Parse(notes), from, to)
	return summary.Text()
}
