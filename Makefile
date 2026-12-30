.PHONY: build run site server-image test vet browser-test cxos-behavioral-cut

build: ## Build the playground server into ./bin
	go build -o ./bin/cxplayground .

# The dmsg and Skychat packages for the chat program of CX OS.
SKYWIRE_CX_COMMIT = a40e341e2d0809b2f981c3bb9f9f4010b45b65b2
SKYWIRE_CX_DIR = $$(cd web && GOPRIVATE=github.com/skycoin/skywire-cx go mod download -json github.com/skycoin/skywire-cx@$(SKYWIRE_CX_COMMIT) | sed -n 's/.*"Dir": "\(.*\)",/\1/p')

# The agent of the desktops, cx-agent with the runner that needs no process.
AGENTS_COMMIT = ab4d97cb901ac59bb6b23af599f052678944cec3
AGENTS_DIR = bin/skycoin-cx-agents-$(AGENTS_COMMIT)

$(AGENTS_DIR)/go.mod:
	git init -q $(AGENTS_DIR)
	git -C $(AGENTS_DIR) fetch -q --depth 1 https://github.com/skycoin/skycoin-cx-agents $(AGENTS_COMMIT)
	git -C $(AGENTS_DIR) checkout -q FETCH_HEAD

# The commit of this repository, whose source licence.html links to.
SOURCE_COMMIT = $$(git rev-parse HEAD)

site: $(AGENTS_DIR)/go.mod ## Build the in-browser playground into ./_site
	rm -rf ./_site
	skywirecx="$(SKYWIRE_CX_DIR)" && cd web && go run ./cmd/site .. ../_site "$$skywirecx" $(AGENTS_DIR) $(AGENTS_COMMIT) $(SOURCE_COMMIT)
	cd web && GOOS=js GOARCH=wasm go build -tags cxfx -o ../_site/cx.wasm ./cmd/cx
	cd web && GOOS=js GOARCH=wasm go build -o ../_site/cxcorefile.wasm ./cmd/cxcorefile
	cd web && GOOS=js GOARCH=wasm go build -o ../_site/cx-core.wasm github.com/skycoin/skycoin-cx/t7-cx-command-core
	cd web && GOOS=js GOARCH=wasm go build -o ../_site/cx-core-image.wasm github.com/skycoin/skycoin-cx/t4-cx-command-image
	cd web && GOOS=js GOARCH=wasm go build -o ../_site/cxdesk.wasm ./cmd/cxdesk
	cd web && GOOS=js GOARCH=wasm go build -o ../_site/netscrape.wasm github.com/0magnet/netscrape/cmd/browser
	cd $(AGENTS_DIR) && GOOS=js GOARCH=wasm go build -ldflags=-s -o ../../_site/cx-agent.wasm ./t1-cx-tools-deskrunner
	cp "$$(cd web && go env GOROOT)/lib/wasm/wasm_exec.js" ./_site/
	cd ./_site && for f in cx.wasm cxcorefile.wasm cx-core.wasm cx-core-image.wasm; do echo "$$f $$(wc -c < $$f)"; done > wasm-sizes.txt

run: build site ## Serve ./_site and the /eval API on :5336 from this directory
	./bin/cxplayground

server-image: site ## Build the docker image of the server with ./_site
	docker build -t cx-playground-server -f docker/cx-playground-server.dockerfile .

test:
	go test ./...

vet:
	go vet ./...

FORTH_DIR = $$(cd browsertest && go list -m -f '{{.Dir}}' github.com/skycoin/skycoin-cx-forth)
CXTESTS_DIR = $$(cd web && go list -m -f '{{.Dir}}' github.com/skycoin/skycoin-cx)/tests
# The commit of the pinned microagents-cx.tools module names the
# skycoin-cx-playground-android files the micro agent tests replay.
MICROAGENTS_COMMIT = $$(go -C browsertest list -m -f '{{.Version}}' github.com/skycoin/skycoin-cx-playground-android/microagents-cx.tools | sed 's/.*-//')
MICROAGENTS_DIR = $$(go -C browsertest mod download -json github.com/skycoin/skycoin-cx-playground-android@$(MICROAGENTS_COMMIT) | sed -n 's/.*"Dir": "\(.*\)",/\1/p')

browser-test: site ## Run the tests in browsertest/tests in headless Brave, flags in BROWSERTEST_FLAGS
	mkdir -p ./_site/forth
	cd browsertest && GOOS=js GOARCH=wasm go build -o ../_site/forth/cxforth.wasm github.com/skycoin/skycoin-cx-forth/cmd/cxforth-wasm
	cp "$(FORTH_DIR)/web/index.html" ./_site/forth/
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" ./_site/forth/
	cd web && go build -o ../bin/cx github.com/skycoin/skycoin-cx && go build -o ../bin/cx-core github.com/skycoin/skycoin-cx/t7-cx-command-core
	cd browsertest && go build -o ../bin/codingbench github.com/skycoin/skycoin-cx-playground-android/microagents-cx.tools
	cd $(AGENTS_DIR) && go build -o ../backendstore ./microagents-cx.tools
	microagents="$(MICROAGENTS_DIR)" && cxtests="$(CXTESTS_DIR)" && cd browsertest && go run . -site ../_site -cx ../bin/cx -codingbench ../bin/codingbench -backendstore ../bin/backendstore -cxtests "$$cxtests" -microagents "$$microagents" $(BROWSERTEST_FLAGS)

# The replays in browsertest/cxos-behavioral-cut compile examples/cxos, which
# import sys/gl and sys/glfw, so they need the cx built with the cxfx tag.
# browser-test leaves bin/cx, which lacks those opcodes. go test runs the test
# binary in the package folder, so the variable needs an absolute path.
cxos-behavioral-cut: ## Build the cxfx-tagged native cx into ./bin and run the replays in browsertest/cxos-behavioral-cut
	cd web && go build -tags cxfx -o ../bin/cx-cxfx github.com/skycoin/skycoin-cx
	cd browsertest && CXOS_BEHAVIORAL_CUT_CX_BIN="$(CURDIR)/bin/cx-cxfx" go test -v ./cxos-behavioral-cut/...
