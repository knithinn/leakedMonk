# leakedMonk 🐒

Hunt for leaked secrets hiding inside AI coding tool configuration files on public GitHub repositories.

leakedMonk scans repos for credentials accidentally committed to files like `.claude/`, `.cursor/`, `.continue/`, `.codex/`, `CLAUDE.md`, `AGENTS.md`, and more.  
It uses [TruffleHog](https://github.com/trufflesecurity/trufflehog) for secret detection.

---

## Why?

AI coding assistants often read sensitive context from their config directories — API keys, database URIs, cloud credentials — to execute commands or pass as environment variables. These files are frequently committed to public repos by mistake.

Example `.claude/` artifact exposing credentials:

```json
{
  "permissions": {
    "allow": [
      "Bash(RAPID7_ENCRYPTED_CREDS='**eP3g488hQ23QiU4kJahhwPKs3PyE**' go test ./pkg/agents/ -run TestRules -v)"
    ]
  }
}
```

leakedMonk finds these automatically at scale.

---

## Install

```bash
go install github.com/yourusername/leakedMonk/cmd/leakedMonk@latest
```

Or build from source:

```bash
git clone https://github.com/yourusername/leakedMonk.git
cd leakedMonk
make build
```

---

## Usage

```bash
GITHUB_TOKEN="ghp_..." ./leakedMonk
```

### Flags

| Flag             | Default        | Description                                          |
|------------------|----------------|------------------------------------------------------|
| `--token`        | `$GITHUB_TOKEN`| GitHub personal access token                         |
| `--max-repos`    | `100`          | Maximum repositories to scan                         |
| `--workers`      | CPU count      | Concurrent clone/scan workers                        |
| `--json`         | `false`        | Output results as JSON                               |
| `--output`       | stdout         | Write results to file                                |
| `--verified-only`| `false`        | Only show verified (live) credentials                |
| `--org`          |                | Only scan repos owned by this GitHub organization    |
| `--user`         |                | Only scan repos owned by this GitHub user            |
| `--verbose`      | `false`        | Show progress and debug information                  |

### Examples

```bash
# Scan up to 50 repos, output JSON to file
leakedMonk --max-repos 50 --json --output results.json

# Verbose scan with 4 workers
leakedMonk --workers 4 --verbose

# Scan a specific org, only verified secrets
leakedMonk --org microsoft --verified-only

# Scan a specific user
leakedMonk --user octocat --verbose
```

---

## How It Works

1. **Discovery** — Searches GitHub Code Search for repositories containing AI coding tool config files (`.claude/`, `.cursor/`, `CLAUDE.md`, `AGENTS.md`, etc.)
2. **Clone** — Shallow-clones matching repositories to a temporary directory
3. **Scan** — Runs TruffleHog against each clone, filtering findings to AI config paths only
4. **Report** — Outputs a table (or JSON) of detected secrets with partial redaction

---

## Project Structure

```
cmd/leakedMonk/main.go    CLI entrypoint
pkg/config/               Config parsing and AI path definitions
pkg/discovery/            GitHub repo discovery via Code Search
pkg/cloner/               Git shallow-clone operations
pkg/scanner/              TruffleHog secret scanning + AI path filtering
pkg/reporter/             Table / JSON output
```

---

## Exit Codes

| Code | Meaning                      |
|------|------------------------------|
| `0`  | No secrets found             |
| `1`  | Secrets found (or runtime error) |
| `2`  | Configuration error          |

---

## Responsible Use

leakedMonk is intended for security research and helping repository owners identify and remediate accidental credential exposure. Do not use it to exploit or extort others.  
Always follow GitHub's [Terms of Service](https://docs.github.com/site-policy/github-terms/github-terms-of-service) and your local laws.

---

## License

MIT
