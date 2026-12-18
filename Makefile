.PHONY: dev audit bench bulma-asset bulma-classes cover cover-html fmt lint pre-commit showcase showcase-export test tidy update-deps

.DEFAULT: help
help:
	@echo "make dev"
	@echo "	setup development environment"
	@echo "make audit"
	@echo "	conduct quality checks"
	@echo "make cover"
	@echo "	generate coverage report (handwritten code only)"
	@echo "make bench"
	@echo "	run benchmarks and allocation budgets"
	@echo "make bulma-asset"
	@echo "	refresh the embedded Bulma stylesheet"
	@echo "make bulma-classes"
	@echo "	refresh the embedded Bulma CSS and class fixture"
	@echo "make cover-html"
	@echo "	generate coverage HTML report (handwritten code only)"
	@echo "make fmt"
	@echo "	fix code format issues"
	@echo "make lint"
	@echo "	run lint checks"
	@echo "make pre-commit"
	@echo "	run pre-commit hooks"
	@echo "make showcase"
	@echo "	serve the documentation and examples site"
	@echo "make showcase-export"
	@echo "	write a static copy of the site to dist/"
	@echo "make test"
	@echo "	execute all tests"
	@echo "make tidy"
	@echo "	clean and tidy dependencies"
	@echo "make update-deps"
	@echo "	update dependencies"

GOTESTSUM := go run gotest.tools/gotestsum@v1.13.0 -f testname -- ./... -race -count=1
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
TESTFLAGS := -shuffle=on
COVERFLAGS := -covermode=atomic
# Coverage excludes templ's generated *_templ.go files. Their statements are a
# mechanical translation of the .templ sources, and most are unreachable
# error-return branches. It also excludes the fixture generator command and the
# example site, which are development tools rather than library code. Report
# the filtered profile so the number measures code that can actually be tested.
COVER_EXCLUDE := _templ.go
COVER_EXCLUDE_TOOLS := internal/bulma/gen\|examples
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
# Keep BULMA_VERSION in sync with internal/bulma/spec.go.
BULMA_VERSION ?= 1.0.4
BULMA_CSS_URL ?= https://cdnjs.cloudflare.com/ajax/libs/bulma/$(BULMA_VERSION)/css/bulma.min.css
BULMA_ASSET := bulma/bulma.min.css

check-pre-commit:
ifeq (, $(shell which pre-commit))
	$(error "pre-commit not in $(PATH), pre-commit (https://pre-commit.com) is required")
endif

dev: check-pre-commit
	pre-commit install

audit:
	go mod verify
	$(GOVULNCHECK) ./...

bench:
	go test ./benchmarks/ -bench . -benchmem -run TestAllocationBudget -count=1

bulma-asset:
	curl -fsSL "$(BULMA_CSS_URL)" -o "$(BULMA_ASSET)"
	@echo "Run 'go test ./bulma' to verify the embedded hash."

bulma-classes: bulma-asset
	go run ./internal/bulma/gen -css "$(BULMA_ASSET)" \
		-version $(BULMA_VERSION) -source "$(BULMA_CSS_URL)" \
		> internal/bulma/testdata/bulma-$(BULMA_VERSION)-classes.txt

cover:
	$(GOTESTSUM) $(TESTFLAGS) $(COVERFLAGS) -coverprofile=coverage.raw.out
	grep -v '$(COVER_EXCLUDE)' coverage.raw.out | grep -v '$(COVER_EXCLUDE_TOOLS)' > coverage.out
	go tool cover -func=coverage.out | tail -1

cover-html:
	$(GOTESTSUM) $(TESTFLAGS) $(COVERFLAGS) -coverprofile=coverage.raw.out
	grep -v '$(COVER_EXCLUDE)' coverage.raw.out | grep -v '$(COVER_EXCLUDE_TOOLS)' > coverage.out
	go tool cover -html=coverage.out

fmt:
	$(GOLANGCI_LINT) fmt

lint:
	$(GOLANGCI_LINT) run

pre-commit: check-pre-commit
	pre-commit run --all-files

showcase:
	go run ./examples/showcase

showcase-export:
	go run ./examples/showcase -out dist

test:
	$(GOTESTSUM) $(TESTFLAGS)

tidy:
	go mod tidy -v

update-deps: tidy
	go get -u ./...
