PREFIX ?= $(HOME)/.local
DESTDIR ?=
GO ?= go
BINARY ?= ansipath
LDFLAGS ?= -s -w

.PHONY: all build install uninstall test man web-docs monochrome no-scripts clean

all: build

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

monochrome:
	CGO_ENABLED=0 $(GO) build -trimpath -tags monochrome -ldflags "$(LDFLAGS)" -o $(BINARY) .

no-scripts:
	CGO_ENABLED=0 $(GO) build -trimpath -tags noscripts -ldflags "$(LDFLAGS)" -o $(BINARY) .

install: build
	@if [ -n "$(DESTDIR)" ]; then \
		mkdir -p "$(DESTDIR)$(PREFIX)/bin" "$(DESTDIR)$(PREFIX)/share/man/man1"; \
		install -m 755 $(BINARY) "$(DESTDIR)$(PREFIX)/bin/$(BINARY)"; \
		install -m 644 man/man1/ansipath.1 "$(DESTDIR)$(PREFIX)/share/man/man1/ansipath.1"; \
	else \
		./$(BINARY) install --prefix "$(PREFIX)"; \
	fi

uninstall:
	rm -f "$(DESTDIR)$(PREFIX)/bin/$(BINARY)" "$(DESTDIR)$(PREFIX)/share/man/man1/ansipath.1"

man:
	@if command -v mandoc >/dev/null 2>&1; then \
		mandoc -Tlint -Wwarning man/man1/ansipath.1; \
	elif command -v groff >/dev/null 2>&1; then \
		warnings="$$(groff -ww -z -mdoc -Tutf8 man/man1/ansipath.1 2>&1)"; \
		test -z "$$warnings" || { printf '%s\n' "$$warnings" >&2; exit 1; }; \
	fi
	mkdir -p "$(DESTDIR)$(PREFIX)/share/man/man1"
	install -m 644 man/man1/ansipath.1 "$(DESTDIR)$(PREFIX)/share/man/man1/ansipath.1"

web-docs:
	@if [ -f site/package.json ] && command -v pnpm >/dev/null 2>&1; then \
		pnpm --dir site install --frozen-lockfile && pnpm --dir site build; \
	elif [ -f mkdocs.yml ] && command -v mkdocs >/dev/null 2>&1; then \
		mkdocs build --strict; \
	else \
		echo "Install mkdocs-material (or pnpm for Astro Starlight) to build local web docs." >&2; \
		exit 1; \
	fi

test:
	test -z "$$(gofmt -l .)"
	$(GO) vet ./...
	$(GO) test -v -race ./...
	sh shell_helpers/varmunge_test.sh
	sh shell_helpers/pathmunge_test.sh
	sh shell_helpers/whichfunc_test.sh
	@if command -v mandoc >/dev/null 2>&1; then mandoc -Tlint -Wwarning man/man1/ansipath.1; fi

clean:
	rm -rf $(BINARY) dist/
