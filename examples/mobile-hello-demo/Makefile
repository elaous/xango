# mobile-hello-demo: one xango component, emitted as Compose and SwiftUI source.
.PHONY: run
run: generate

.PHONY: generate
generate:
	cd ../.. && go run ./cmd/xgc examples/mobile-hello-demo
	go run . .

.PHONY: test
test: generate
	cd ../.. && go test ./examples/mobile-hello-demo/...
