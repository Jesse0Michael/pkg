.PHONY: test build proto check


MODULES := $(shell find . -maxdepth 2 -name 'go.mod' -not -path './.git/*' -not -path './vendor/*' -exec dirname {} \; | sort | grep -v '^\.$$')

# CI runs on linux/amd64, so lint and vuln analyze that platform on every machine.
CI_PLATFORM := GOOS=linux GOARCH=amd64

define modules
	@failures=""; \
	for dir in $(MODULES); do \
		echo "==> $$dir"; \
		if ! (cd $$dir && $(1)); then \
			failures="$$failures $$dir"; \
		fi; \
	done; \
	if [ -n "$$failures" ]; then \
		echo "FAILED MODULES:$$failures"; \
		exit 1; \
	fi
endef

#################################################################################
# BUILD COMMANDS
#################################################################################
# go work sync can raise module requirements, so it runs before go mod tidy.
tidy:
	go work sync
	$(call modules, go mod tidy)

generate:
	buf generate
	$(call modules, go generate ./...)

#################################################################################
# TEST COMMANDS
#################################################################################
test:
	$(call modules, go test -cover ./...)

lint:
	$(call modules, $(CI_PLATFORM) $$(go tool -n golangci-lint) run ./...)

cover:
	go test -coverpkg ./internal/... -coverprofile coverage.out ./... && go tool cover -html=coverage.out

vuln:
	$(call modules, $(CI_PLATFORM) $$(go tool -n govulncheck) -test ./...)

# check runs the CI lint job and fails if tidy or generate change a file.
check: tidy generate
	git status --short
	git diff --quiet
	$(MAKE) lint
	$(MAKE) vuln
