package runner

import (
	"fmt"
	"net/http"

	"github.com/prashtx/docscripter/internal/config"
	script "google.golang.org/api/script/v1"
)

// ScriptError represents an error returned by the Apps Script runtime.
type ScriptError struct {
	Message    string
	Type       string
	StackTrace []StackFrame
}

// StackFrame is a single frame in an Apps Script stack trace.
type StackFrame struct {
	Function   string
	LineNumber int
}

func (e *ScriptError) Error() string {
	s := "script error: " + e.Message
	if e.Type != "" {
		s += " (" + e.Type + ")"
	}
	for _, f := range e.StackTrace {
		s += "\n  " + f.Function + ":" + fmt.Sprintf("%d", f.LineNumber)
	}
	return s
}

// NewService creates the Apps Script API service.
func NewService(client *http.Client) (*script.Service, error) {
	panic("not implemented")
}

// Setup runs the interactive first-time setup.
func Setup(srv *script.Service, cfg config.Config, configDir string, logf func(string, ...any)) (config.Config, error) {
	panic("not implemented")
}

// PushContent updates the script project with the user's code.
func PushContent(srv *script.Service, scriptID, userCode string) error {
	panic("not implemented")
}

// Execute runs the script against a Google Doc and returns the result.
func Execute(srv *script.Service, deploymentID, docID string) (any, error) {
	panic("not implemented")
}
