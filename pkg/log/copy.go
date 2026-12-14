package log

import (
	"fmt"
	"io"
	"strings"

	"github.com/sirupsen/logrus"
)

type copyHook struct{ w io.Writer }

func (h copyHook) Levels() []logrus.Level { return logrus.AllLevels }

func (h copyHook) Fire(e *logrus.Entry) error {
	_, err := fmt.Fprintln(h.w, strings.TrimRight(e.Message, "\n"))
	return err
}

func CopyMessagesTo(w io.Writer) (stop func()) {
	old := stdoutLogger.ReplaceHooks(make(logrus.LevelHooks))
	stdoutLogger.AddHook(copyHook{w})
	return func() { stdoutLogger.ReplaceHooks(old) }
}
