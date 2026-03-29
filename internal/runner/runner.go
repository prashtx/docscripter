package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/prashtx/docscripter/internal/config"
	"google.golang.org/api/option"
	script "google.golang.org/api/script/v1"
)

const runnerSource = `function docscripterRun(docId) {
  var doc = DocumentApp.openById(docId);
  return main(doc, docId);
}
`

const placeholderUserScript = `function main(doc, docId) {
  return { title: doc.getName(), docId: docId };
}
`

func manifest() string {
	return `{
  "timeZone": "America/New_York",
  "runtimeVersion": "V8",
  "exceptionLogging": "CLOUD",
  "executionApi": {
    "access": "MYSELF"
  },
  "oauthScopes": [
    "https://www.googleapis.com/auth/documents",
    "https://www.googleapis.com/auth/drive.readonly",
    "https://www.googleapis.com/auth/script.external_request"
  ]
}`
}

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
	var b strings.Builder
	b.WriteString("script error: ")
	b.WriteString(e.Message)
	if e.Type != "" {
		b.WriteString(" (")
		b.WriteString(e.Type)
		b.WriteString(")")
	}
	for _, f := range e.StackTrace {
		fmt.Fprintf(&b, "\n  %s:%d", f.Function, f.LineNumber)
	}
	return b.String()
}

// NewService creates the Apps Script API service.
func NewService(client *http.Client) (*script.Service, error) {
	return script.NewService(context.Background(), option.WithHTTPClient(client))
}

// CreateProject creates a new standalone Apps Script project.
func CreateProject(srv *script.Service, title string) (string, error) {
	proj, err := srv.Projects.Create(&script.CreateProjectRequest{
		Title: title,
	}).Do()
	if err != nil {
		return "", fmt.Errorf("create project: %w", err)
	}
	return proj.ScriptId, nil
}

// PushContent updates the script project with the user's code, the runner
// shim, and the manifest.
func PushContent(srv *script.Service, scriptID, userCode string) error {
	content := &script.Content{
		ScriptId: scriptID,
		Files: []*script.File{
			{
				Name:   "Runner",
				Type:   "SERVER_JS",
				Source: runnerSource,
			},
			{
				Name:   "UserScript",
				Type:   "SERVER_JS",
				Source: userCode,
			},
			{
				Name:   "appsscript",
				Type:   "JSON",
				Source: manifest(),
			},
		},
	}
	_, err := srv.Projects.UpdateContent(scriptID, content).Do()
	if err != nil {
		return fmt.Errorf("update content: %w", err)
	}
	return nil
}

// PushPlaceholder pushes the runner + a placeholder user script to the project.
func PushPlaceholder(srv *script.Service, scriptID string) error {
	return PushContent(srv, scriptID, placeholderUserScript)
}

// CreateVersion creates a new immutable version of the script project.
func CreateVersion(srv *script.Service, scriptID, description string) (int64, error) {
	ver, err := srv.Projects.Versions.Create(scriptID, &script.Version{
		Description: description,
	}).Do()
	if err != nil {
		return 0, fmt.Errorf("create version: %w", err)
	}
	return ver.VersionNumber, nil
}

// Deploy creates an API executable deployment for the given version.
func Deploy(srv *script.Service, scriptID string, versionNumber int64) (string, error) {
	dep, err := srv.Projects.Deployments.Create(scriptID, &script.DeploymentConfig{
		VersionNumber: versionNumber,
		Description:   "docscripter API executable",
	}).Do()
	if err != nil {
		return "", fmt.Errorf("create deployment: %w", err)
	}
	return dep.DeploymentId, nil
}

// Execute runs the docscripterRun function via scripts.run with devMode=true.
// The Go client's Scripts.Run takes the script project ID (not a deployment ID).
func Execute(srv *script.Service, scriptID, docID string) (any, error) {
	req := &script.ExecutionRequest{
		Function:   "docscripterRun",
		Parameters: []any{docID},
		DevMode:    true,
	}
	op, err := srv.Scripts.Run(scriptID, req).Do()
	if err != nil {
		return nil, fmt.Errorf("scripts.run: %w", err)
	}

	if op.Error != nil {
		return nil, parseScriptError(op)
	}

	if op.Response == nil {
		return nil, nil
	}

	var respMap map[string]any
	if err := json.Unmarshal(op.Response, &respMap); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return respMap["result"], nil
}

func parseScriptError(op *script.Operation) *ScriptError {
	se := &ScriptError{
		Message: "unknown script error",
	}
	if op.Error.Message != "" {
		se.Message = op.Error.Message
	}

	if len(op.Error.Details) == 0 {
		return se
	}

	var detail map[string]any
	if err := json.Unmarshal(op.Error.Details[0], &detail); err != nil {
		return se
	}

	if msg, ok := detail["errorMessage"].(string); ok {
		se.Message = msg
	}
	if typ, ok := detail["errorType"].(string); ok {
		se.Type = typ
	}
	if traces, ok := detail["scriptStackTraceElements"].([]any); ok {
		for _, elem := range traces {
			if m, ok := elem.(map[string]any); ok {
				frame := StackFrame{}
				if fn, ok := m["function"].(string); ok {
					frame.Function = fn
				}
				if ln, ok := m["lineNumber"].(float64); ok {
					frame.LineNumber = int(ln)
				}
				se.StackTrace = append(se.StackTrace, frame)
			}
		}
	}
	return se
}

// Setup runs the interactive first-time setup flow.
func Setup(srv *script.Service, cfg config.Config, configDir string, logf func(string, ...any)) (config.Config, error) {
	if cfg.ScriptID == "" {
		logf("creating new Apps Script project")
		scriptID, err := CreateProject(srv, "docscripter")
		if err != nil {
			return cfg, err
		}
		cfg.ScriptID = scriptID
		logf("project created: %s", scriptID)

		if err := PushPlaceholder(srv, scriptID); err != nil {
			return cfg, fmt.Errorf("push initial content: %w", err)
		}
	}

	fmt.Fprintf(os.Stderr, "\n"+
		"Script project created: https://script.google.com/d/%s/edit\n\n"+
		"Complete this one-time setup:\n"+
		"  1. Open the link above in your browser\n"+
		"  2. Go to Project Settings (gear icon on the left)\n"+
		"  3. Under \"Google Cloud Platform (GCP) Project\", click \"Change project\"\n"+
		"  4. Enter your GCP project number (find it at https://console.cloud.google.com)\n"+
		"  5. Click \"Set project\"\n\n"+
		"Press Enter when done...",
		cfg.ScriptID,
	)

	waitForEnter()

	if cfg.DeploymentID == "" {
		logf("creating version")
		ver, err := CreateVersion(srv, cfg.ScriptID, "docscripter initial version")
		if err != nil {
			return cfg, err
		}
		logf("version %d created", ver)

		logf("creating API executable deployment")
		depID, err := Deploy(srv, cfg.ScriptID, ver)
		if err != nil {
			return cfg, err
		}
		cfg.DeploymentID = depID
		logf("deployment created: %s", depID)
	}

	return cfg, nil
}

// waitForEnter reads a line from /dev/tty (or stdin as fallback).
func waitForEnter() {
	tty, err := os.Open("/dev/tty")
	if err != nil {
		var b [1]byte
		_, _ = os.Stdin.Read(b[:])
		return
	}
	defer tty.Close()
	var b [256]byte
	_, _ = tty.Read(b[:])
}
