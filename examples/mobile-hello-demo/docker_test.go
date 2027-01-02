package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runMake(t *testing.T, path string, args ...string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	cmd := exec.Command("make", append([]string{"--no-print-directory"}, args...)...)
	cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + path}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func script(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestDockerBuildMountsVolumes(t *testing.T) {
	docker := filepath.Join(t.TempDir(), "docker")
	script(t, docker, `echo "docker $*"`)
	out, err := runMake(t, os.Getenv("PATH"), "docker-build-android", "DOCKER="+docker, "ANDROID_ACCEPT_LICENSES=yes")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{
		"docker build --platform linux/amd64 -t xango-android-build docker",
		"--user ",
		"-e ANDROID_ACCEPT_LICENSES=yes",
		"-v xango-android-sdk:/opt/android-sdk",
		"-v xango-android-gradle:/cache/gradle",
		"-v xango-android-go:/cache/go",
		"-v xango-android-home:/cache/home",
		"xango-android-build make container-build-android",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestContainerSDK(t *testing.T) {
	sdk, tools := t.TempDir(), t.TempDir()
	log := filepath.Join(tools, "sdkmanager.log")
	script(t, filepath.Join(tools, "java"), `echo 'openjdk version "17.0.1"' >&2`)
	script(t, filepath.Join(tools, "javac"), "exit 0")
	script(t, filepath.Join(sdk, "cmdline-tools", "latest", "bin", "sdkmanager"), `echo "$*" >> "`+log+`"`)
	path := tools + string(os.PathListSeparator) + os.Getenv("PATH")
	args := []string{"container-sdk", "ANDROID_HOME=" + sdk}

	out, err := runMake(t, path, args...)
	if err == nil || !strings.Contains(out, "ANDROID_ACCEPT_LICENSES=yes") {
		t.Fatalf("want a licence refusal, got %v\n%s", err, out)
	}
	if _, err := os.Stat(log); err == nil {
		t.Fatal("sdkmanager ran without licence acceptance")
	}

	if out, err = runMake(t, path, append(args, "ANDROID_ACCEPT_LICENSES=yes")...); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	first, err := os.ReadFile(log)
	if err != nil || !strings.Contains(string(first), "platforms;android-34") {
		t.Fatalf("sdkmanager did not install the platform: %v\n%s", err, first)
	}

	if out, err = runMake(t, path, args...); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if again, _ := os.ReadFile(log); string(again) != string(first) {
		t.Fatalf("sdkmanager ran again:\n%s", again)
	}
}
