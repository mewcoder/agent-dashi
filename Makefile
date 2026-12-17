.PHONY: dev check build

GO := go
ifneq ($(wildcard .mygo/bin/go),)
GO := .mygo/bin/go
export PATH := $(CURDIR)/.mygo/bin:$(PATH)
endif

dev:
	$(GO) tool mygo dev

check:
	$(GO) mod tidy -diff
	@files=$$(git ls-files -z --cached --others --exclude-standard -- '*.go' | xargs -0 gofmt -l) && \
		if [ -n "$$files" ]; then \
			echo "Run gofmt on the following files"; \
			echo "$$files"; \
			exit 1; \
		fi
	$(GO) vet ./...
	mkdir -p build
	$(GO) test -artifacts -outputdir="$(CURDIR)/build" ./...

build:
	$(GO) tool mygo build
