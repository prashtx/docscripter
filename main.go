package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/prashtx/docscripter/internal/auth"
	"github.com/prashtx/docscripter/internal/config"
	"github.com/prashtx/docscripter/internal/docurl"
	"github.com/prashtx/docscripter/internal/runner"
)

var (
	credentialsPath string
	forceSetup      bool
	verbose         bool
)

func init() {
	flag.StringVar(&credentialsPath, "credentials", "", "path to OAuth credentials.json (default: ~/.config/docscripter/credentials.json)")
	flag.BoolVar(&forceSetup, "setup", false, "force re-run of interactive setup")
	flag.BoolVar(&verbose, "verbose", false, "verbose logging to stderr")
	flag.BoolVar(&verbose, "v", false, "verbose logging to stderr (shorthand)")
}

func logVerbose(format string, args ...any) {
	if verbose {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}

func fatalf(code int, format string, args ...any) {
	fmt.Fprintf(os.Stderr, "docscripter: "+format+"\n", args...)
	os.Exit(code)
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: docscripter [flags] <google-doc-url> [script-file]\n\n")
		fmt.Fprintf(os.Stderr, "Execute a JavaScript (Apps Script) file against a Google Doc.\n")
		fmt.Fprintf(os.Stderr, "The script must define: function main(doc, docId) { ... }\n\n")
		fmt.Fprintf(os.Stderr, "If script-file is omitted, the script is read from stdin.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 && !forceSetup {
		flag.Usage()
		os.Exit(2)
	}

	configDir, err := config.Dir()
	if err != nil {
		fatalf(2, "config directory: %v", err)
	}

	if credentialsPath == "" {
		credentialsPath = config.CredentialsPath(configDir)
	}

	credJSON, err := os.ReadFile(credentialsPath)
	if err != nil {
		fatalf(2, "cannot read credentials file %s: %v\n\n"+
			"Download OAuth credentials from the Google Cloud Console:\n"+
			"  https://console.cloud.google.com/apis/credentials\n"+
			"Save the file to: %s", credentialsPath, err, config.CredentialsPath(configDir))
	}

	logVerbose("using credentials from %s", credentialsPath)

	client, err := auth.GetClient(credJSON, config.TokenPath(configDir), logVerbose)
	if err != nil {
		fatalf(2, "authentication failed: %v", err)
	}

	srv, err := runner.NewService(client)
	if err != nil {
		fatalf(2, "failed to create Apps Script service: %v", err)
	}

	cfg, err := config.Load(configDir)
	if err != nil && !os.IsNotExist(err) {
		fatalf(2, "failed to load config: %v", err)
	}

	if forceSetup || cfg.ScriptID == "" || cfg.DeploymentID == "" {
		logVerbose("running setup flow")
		cfg, err = runner.Setup(srv, cfg, configDir, logVerbose)
		if err != nil {
			fatalf(2, "setup failed: %v", err)
		}
		if err := config.Save(configDir, cfg); err != nil {
			fatalf(2, "failed to save config: %v", err)
		}
		if forceSetup && len(args) < 1 {
			fmt.Fprintln(os.Stderr, "Setup complete.")
			return
		}
	}

	if len(args) < 1 {
		flag.Usage()
		os.Exit(2)
	}

	docID, err := docurl.Parse(args[0])
	if err != nil {
		fatalf(2, "%v", err)
	}
	logVerbose("document ID: %s", docID)

	var scriptContent []byte
	if len(args) >= 2 {
		scriptContent, err = os.ReadFile(args[1])
		if err != nil {
			fatalf(2, "cannot read script file: %v", err)
		}
		logVerbose("read script from %s (%d bytes)", args[1], len(scriptContent))
	} else {
		scriptContent, err = io.ReadAll(os.Stdin)
		if err != nil {
			fatalf(2, "cannot read script from stdin: %v", err)
		}
		logVerbose("read script from stdin (%d bytes)", len(scriptContent))
	}

	if len(scriptContent) == 0 {
		fatalf(2, "script is empty")
	}

	logVerbose("pushing script to project %s", cfg.ScriptID)
	if err := runner.PushContent(srv, cfg.ScriptID, string(scriptContent)); err != nil {
		fatalf(2, "failed to push script: %v", err)
	}

	logVerbose("executing script against document %s", docID)
	result, err := runner.Execute(srv, cfg.DeploymentID, docID)
	if err != nil {
		if scriptErr, ok := err.(*runner.ScriptError); ok {
			fmt.Fprintln(os.Stderr, scriptErr.Error())
			os.Exit(1)
		}
		fatalf(2, "execution failed: %v", err)
	}

	if result != nil {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil {
			fatalf(2, "failed to encode result: %v", err)
		}
	}
}
