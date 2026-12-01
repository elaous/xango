package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/elaous/xango"
	"github.com/elaous/xango/examples/mobile-hello-demo/hellomobile"
	"github.com/elaous/xango/mobilegen"
)

func tree() xango.Node {
	noop := func(xango.Event) {}
	return hellomobile.Hello(hellomobile.HelloProps{Name: "xango", Greetings: 0, OnName: noop, OnGreet: noop})
}

func generate(dir string) error {
	opts := mobilegen.Options{Name: "Hello", Package: "br.example.hello", Styles: hellomobile.Styles}
	kt, err := mobilegen.Kotlin(tree(), opts)
	if err != nil {
		return err
	}
	sw, err := mobilegen.Swift(tree(), opts)
	if err != nil {
		return err
	}
	for _, w := range append(kt.Warnings, sw.Warnings...) {
		fmt.Fprintln(os.Stderr, "no native style for class", w)
	}
	files := map[string]string{
		filepath.Join(dir, "android", "app", "src", "main", "java", "br", "example", "hello", "Hello.kt"): kt.Source,
		filepath.Join(dir, "ios", "Sources", "HelloUI", "Hello.swift"):                                    sw.Source,
	}
	for path, src := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := generate(dir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
