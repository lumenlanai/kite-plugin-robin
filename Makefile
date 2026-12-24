GO ?= go

.PHONY: schemas package check

# Refresh the input schemas in plugin.json from testdata/tools.json.
schemas:
	$(GO) run ./cmd/schemas

package:
	@set -eu; \
	name=$$(jq -er .name plugin.json); \
	version=$$(jq -er .version plugin.json); \
	output="$(CURDIR)/dist"; \
	staging=$$(mktemp -d); \
	trap 'rm -rf "$$staging"' EXIT; \
	mkdir -p "$$output" "$$staging/any"; \
	cp -R plugin.json mcp.json LICENSE skills assets "$$staging/any/"; \
	archive="$$staging/$$name-$$version-any.zip"; \
	(cd "$$staging/any" && zip -q -r "$$archive" .); \
	mv "$$archive" "$$output/"

check: package
	$(GO) test -count=1 ./...
	@set -eu; \
	name=$$(jq -er .name plugin.json); \
	version=$$(jq -er .version plugin.json); \
	$(GO) run ./cmd/checkicon "dist/$$name-$$version-any.zip"
