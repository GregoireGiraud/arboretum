.PHONY: build test verify-on verify-reset verify-status verify-off verify-dashboard verify-demo
build:
	CGO_ENABLED=0 go build -o bin/arb ./cmd/arb
test:
	go test ./...
.PHONY: format
format:
	gofmt -w cmd
verify-on verify-reset verify-status verify-off verify-dashboard verify-demo: build
	node .agents/skills/verify-arboretum/control.mjs $(@:verify-%=%) --demo
