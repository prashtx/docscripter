# docscripter

A Go CLI tool for executing JavaScript (Google Apps Script) against a Google
Docs document.

## Prerequisites

1. **Go 1.21+** installed.
2. A **Google Cloud project** with the **Apps Script API** enabled.
3. **OAuth 2.0 desktop credentials** for that project.

## Google Cloud Setup

1. Go to the [Google Cloud Console](https://console.cloud.google.com/) and
   create a new project (or select an existing one). Note the **project
   number** (on the project dashboard).

2. Enable the **Google Apps Script API**:
   <https://console.cloud.google.com/apis/library/script.googleapis.com>

3. Configure the **OAuth consent screen**:
   - Go to **Google Auth platform → Branding**.
   - Set the app name and support email.
   - Under **Audience**, choose *Internal* (or *External* for personal
     accounts).

4. Create **OAuth credentials**:
   - Go to **Google Auth platform → Clients**.
   - Click **Create Client → Desktop app**.
   - Download the JSON file and save it as:
     ```
     ~/.config/docscripter/credentials.json
     ```

## Installation

```bash
go install github.com/prashtx/docscripter@latest
```

Or build from source:

```bash
git clone https://github.com/prashtx/docscripter.git
cd docscripter
go build -o docscripter .
```

## First Run (One-Time Setup)

On first run, docscripter will:
1. Open your browser for OAuth authorization.
2. Create an Apps Script project.
3. Ask you to associate the project with your GCP project number (a one-time
   manual step in the Apps Script editor).
4. Deploy the project as an API executable.

```bash
docscripter --setup
```

## Usage

```
docscripter [flags] <google-doc-url> [script-file]
```

If `script-file` is omitted, the script is read from **stdin**.

### Flags

| Flag | Description |
|------|-------------|
| `--credentials PATH` | Path to `credentials.json` (default: `~/.config/docscripter/credentials.json`) |
| `--setup` | Force re-run of interactive setup |
| `--verbose`, `-v` | Verbose logging to stderr |

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Script execution error (Apps Script threw an exception) |
| 2 | Tool error (auth, config, network, bad arguments) |

## Writing Scripts

Your script must define a `main` function that receives two arguments:

- `doc` — a Google Apps Script
  [Document](https://developers.google.com/apps-script/reference/document/document)
  object for the target document.
- `docId` — the document's ID string.

Return a value from `main` and it will be printed as JSON to stdout.

### Example

```javascript
function main(doc, docId) {
  var body = doc.getBody();
  return {
    title: doc.getName(),
    wordCount: body.getText().split(/\s+/).filter(function(w) { return w; }).length
  };
}
```

### Running

```bash
# From a file
docscripter 'https://docs.google.com/document/d/1abc.../edit' script.js

# From stdin
echo 'function main(doc) { return doc.getName(); }' | docscripter 'https://docs.google.com/document/d/1abc.../edit'

# Piped from another command
cat script.js | docscripter 'https://docs.google.com/document/d/1abc.../edit'
```

## How It Works

1. Parses the Google Doc ID from the URL.
2. Pushes your script + a runner shim to a standalone Apps Script project.
3. Calls `scripts.run` (with `devMode: true`) to execute the script.
4. Returns the result as JSON on stdout.

The Apps Script project is reused across all invocations. Each run overwrites
the previous script content — no state is retained between calls.
