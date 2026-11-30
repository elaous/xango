# mobile-hello-demo: one xango component, emitted as Compose and SwiftUI source.
.PHONY: run
run: generate
	go run . .

.PHONY: generate
generate:
	cd ../.. && go run ./cmd/xgc examples/mobile-hello-demo

.PHONY: test
test: generate
	cd ../.. && go test ./examples/mobile-hello-demo/...
