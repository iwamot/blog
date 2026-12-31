#!/bin/bash
set -e

# mise
eval "$(mise activate bash)"
mise fmt
mise install

# Go
mise run licenses go
mise run tables go
govulncheck ./...
go fix ./...
gofmt -w .
go vet ./...
go test ./...

# Run shared lint tasks
mise run gha-lint
mise run shell-lint

# Regenerate OGP cards. Output is deterministic, so the git diff check below
# flags any card that was not regenerated and committed.
go run ./tools/ogp content/articles/*/

# Build the site as pages.yml does, so an error in an article, a layout or the
# theme stops here instead of on main. The result is thrown away.
SITE=$(mktemp -d)
trap 'rm -rf "$SITE"' EXIT
HUGO_ENVIRONMENT=production HUGO_ENV=production hugo \
  --gc --minify \
  --baseURL https://blog.iwamot.com/ \
  --destination "$SITE"

# Check for uncommitted changes
git diff --exit-code
