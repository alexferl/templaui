.PHONY: dev audit bench cover cover-html fmt lint pre-commit test tidy update-deps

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
	@echo "make cover-html"
	@echo "	generate coverage HTML report (handwritten code only)"
	@echo "make fmt"
	@echo "	fix code format issues"
	@echo "make lint"
	@echo "	run lint checks"
	@echo "make pre-commit"
	@echo "	run pre-commit hooks"
	@echo "make test"
	@echo "	execute all tests"
	@echo "make tidy"
	@echo "	clean and tidy dependencies"
	@echo "make update-deps"
	@echo "	update dependencies"

GOTESTSUM := go run gotest.tools/gotestsum@latest -f testname -- ./... -race -count=1
TESTFLAGS := -shuffle=on
COVERFLAGS := -covermode=atomic
# Coverage excludes templ's generated *_templ.go files. Their statements are a
# mechanical translation of the .templ sources, and most are unreachable
# error-return branches. Report the filtered profile so the number measures
# code that can actually be tested.
COVER_EXCLUDE := _templ.go
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

check-pre-commit:
ifeq (, $(shell which pre-commit))
	$(error "pre-commit not in $(PATH), pre-commit (https://pre-commit.com) is required")
endif

dev: check-pre-commit
	pre-commit install

audit:
	go mod verify
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

bench:
	go test ./benchmarks/ -bench . -benchmem -run TestAllocationBudget -count=1

cover:
	$(GOTESTSUM) $(TESTFLAGS) $(COVERFLAGS) -coverprofile=coverage.raw.out
	grep -v '$(COVER_EXCLUDE)' coverage.raw.out > coverage.out
	go tool cover -func=coverage.out | tail -1

cover-html:
	$(GOTESTSUM) $(TESTFLAGS) $(COVERFLAGS) -coverprofile=coverage.raw.out
	grep -v '$(COVER_EXCLUDE)' coverage.raw.out > coverage.out
	go tool cover -html=coverage.out

fmt:
	$(GOLANGCI_LINT) fmt

lint:
	$(GOLANGCI_LINT) run

pre-commit: check-pre-commit
	pre-commit run --all-files

test:
	$(GOTESTSUM) $(TESTFLAGS)

tidy:
	go mod tidy -v

update-deps: tidy
	go get -u ./...
