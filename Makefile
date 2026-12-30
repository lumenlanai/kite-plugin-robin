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
	bundle="$$staging/any"; \
	find "$$bundle" -type d -exec chmod 0755 {} +; \
	find "$$bundle" -type f -exec chmod 0644 {} +; \
	find "$$bundle" -type f -exec env TZ=UTC touch -t 202001010000.00 {} +; \
	find "$$bundle" -depth -type d -exec env TZ=UTC touch -t 202001010000.00 {} +; \
	archive="$$staging/$$name-$$version-any.zip"; \
	(cd "$$bundle" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | TZ=UTC ZIPOPT= zip -q -X -@ "$$archive"); \
	mv "$$archive" "$$output/"

check: package
	$(GO) test -count=1 ./...
	@set -eu; \
	name=$$(jq -er .name plugin.json); \
	version=$$(jq -er .version plugin.json); \
	$(GO) run ./cmd/checkicon "dist/$$name-$$version-any.zip"
