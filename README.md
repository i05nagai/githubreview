# githubreview

Posts [checkstyle-format](https://checkstyle.org/) XML violations as inline GitHub pull request review comments.

## What it does

`githubreview` reads a checkstyle XML report and posts each violation as an inline review comment on the specified GitHub PR. Only violations whose lines appear in the PR's diff can become inline comments; the remainder are collected into a Markdown table in the review body.

## Installation

```sh
go install githubreview@latest
```

Or build from source:

```sh
git clone https://github.com/i05nagai/githubreview
cd githubreview
make build   # produces ./githubreview
```

## Usage

```
githubreview [flags] <checkstyle-file> <pr-url>
```

### Arguments

| Argument | Description |
|----------|-------------|
| `<checkstyle-file>` | Path to the checkstyle XML report |
| `<pr-url>` | Full GitHub PR URL — `https://github.com/owner/repo/pull/42` |

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--token` | | GitHub personal access token. Falls back to `GITHUB_TOKEN` env var. Requires `pull-requests: write`. |
| `--strip-prefix` | | Prefix to strip from absolute checkstyle paths before matching against PR files (see below). |
| `--dry-run` | | Print the review JSON to stdout instead of posting to GitHub. |

### Examples

```sh
# Token from environment variable
GITHUB_TOKEN=ghp_xxx githubreview checkstyle-result.xml \
  https://github.com/owner/repo/pull/42

# Strip the CI workspace prefix from absolute paths
githubreview \
  --strip-prefix /home/runner/work/myrepo/myrepo/ \
  checkstyle-result.xml \
  https://github.com/owner/repo/pull/42

# Preview the review JSON without posting
githubreview --dry-run checkstyle-result.xml \
  https://github.com/owner/repo/pull/42
```

## --strip-prefix explained

Checkstyle tools typically embed absolute paths in their reports:

```xml
<file name="/home/runner/work/myrepo/myrepo/src/main.go">
```

The GitHub API returns paths relative to the repo root:

```
src/main.go
```

Pass the absolute workspace prefix with `--strip-prefix` to bridge the gap:

```sh
--strip-prefix /home/runner/work/myrepo/myrepo/
```

`/home/runner/work/myrepo/myrepo/src/main.go` becomes `src/main.go`.

## Violations not in the diff

Lines that are not part of the PR diff cannot receive inline comments. Those violations are instead listed in the review body as a Markdown table:

```
## Checkstyle violations not in diff

| File | Line | Severity | Message |
|------|------|----------|---------|
| src/legacy.go | 12 | warning | line too long |
```

## GitHub Actions

Use this repository as a composite action. Add a step after the step that generates your checkstyle report:

```yaml
- name: Post checkstyle review comments
  uses: i05nagai/githubreview@v1
  with:
    checkstyle-file: checkstyle-result.xml
    pull-request-number: ${{ github.event.pull_request.number }}
    github-token: ${{ secrets.GITHUB_TOKEN }}
    strip-prefix: ${{ github.workspace }}/
```

The job needs `pull-requests: write` permission:

```yaml
permissions:
  contents: read
  pull-requests: write
```

See [`.github/workflows/checkstyle-review.yml`](.github/workflows/checkstyle-review.yml) for a full example workflow.

### Action inputs

| Input | Required | Default | Description |
|-------|----------|---------|-------------|
| `checkstyle-file` | yes | | Path to the checkstyle XML file, e.g. `checkstyle-result.xml` |
| `pull-request-number` | yes | | PR number — typically `${{ github.event.pull_request.number }}` |
| `github-token` | no | `${{ github.token }}` | Token with `pull-requests: write` |
| `strip-prefix` | no | | Prefix to strip from absolute checkstyle paths — typically `${{ github.workspace }}/` |
| `dry-run` | no | `false` | Set to `true` to log the review JSON without posting |
