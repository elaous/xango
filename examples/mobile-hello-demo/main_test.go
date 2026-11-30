package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommittedOutputMatchesGenerator(t *testing.T) {
	dir := t.TempDir()
	if err := generate(dir); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"android/app/src/main/java/br/example/hello/Hello.kt", "ios/Sources/HelloUI/Hello.swift"} {
		got, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(rel)
		if err != nil {
			t.Fatalf("committed %s missing (run make generate): %v", rel, err)
		}
		if string(got) != string(want) {
			t.Errorf("%s is stale; run `make generate` in examples/mobile-hello-demo", rel)
		}
	}
}
