# mobile-hello-demo: one xango component, emitted as Compose and SwiftUI source.
#
#   make generate        regenerate hello.xg.go and the Kotlin and Swift sources
#   make setup-android   install the Android SDK (needs ANDROID_ACCEPT_LICENSES=yes)
#   make bind-android    bind the Go app into android/app/libs/hello.aar (gomobile)
#   make build-android   assemble the debug APK (uses hello.aar when present)
#   make setup-ios       check Xcode and the iOS SDK (macOS only)
#   make bind-ios        bind the Go app into ios/Hellomobile.xcframework (macOS only)
#   make build-ios       build the Swift package for the iOS simulator (macOS only)
#   make build-mobile    build-android, then build-ios
#   make docker-build-android  bind and build the APK inside Docker

ANDROID_HOME ?=
ifeq ($(strip $(ANDROID_HOME)),)
override ANDROID_HOME := $(HOME)/Android/Sdk
endif
export ANDROID_HOME
ANDROID_ACCEPT_LICENSES ?=
GRADLE ?= gradle
ANDROID_NDK_VERSION := 26.3.11579264
ANDROID_NDK_HOME ?= $(ANDROID_HOME)/ndk/$(ANDROID_NDK_VERSION)
export ANDROID_NDK_HOME
TOOLS_BIN ?= $(CURDIR)/.bin

CMDLINE_TOOLS_VERSION := 11076708
UNAME := $(shell uname -s)
ifeq ($(UNAME),Darwin)
CMDLINE_TOOLS_OS := mac
CMDLINE_TOOLS_SHA1 := 37fb7dd41005b3b4ca6ea48ac27074b6fc4e3236
else
CMDLINE_TOOLS_OS := linux
CMDLINE_TOOLS_SHA1 := d313adb7aedccf6cf0cfca51ec180f0059f5f8f8
endif
CMDLINE_TOOLS_ZIP := commandlinetools-$(CMDLINE_TOOLS_OS)-$(CMDLINE_TOOLS_VERSION)_latest.zip
SDKMANAGER := $(ANDROID_HOME)/cmdline-tools/latest/bin/sdkmanager
SHA1 := $(shell command -v shasum >/dev/null 2>&1 && echo "shasum -a 1" || echo sha1sum)

.PHONY: run
run: generate

.PHONY: generate
generate:
	cd ../.. && go run ./cmd/xgc examples/mobile-hello-demo
	go run . .

.PHONY: test
test: generate
	go test ./...

.PHONY: check-jdk
check-jdk:
	@command -v java >/dev/null 2>&1 && command -v javac >/dev/null 2>&1 || { echo "a JDK 17 or newer (with javac) is required"; exit 1; }
	@major=$$(java -version 2>&1 | sed -n 's/.*version "\([0-9]*\).*/\1/p' | head -n 1); \
		[ "$${major:-0}" -ge 17 ] || { echo "a JDK 17 or newer is required (found $${major:-none})"; exit 1; }

.PHONY: setup-android
setup-android: check-jdk
	@if [ "$(ANDROID_ACCEPT_LICENSES)" != yes ]; then \
		echo "Installing the Android SDK means accepting Google's licences (https://developer.android.com/studio/terms)."; \
		echo "Re-run with ANDROID_ACCEPT_LICENSES=yes to accept them."; \
		exit 1; \
	fi
	@command -v curl >/dev/null 2>&1 || { echo "curl is required"; exit 1; }
	@command -v unzip >/dev/null 2>&1 || { echo "unzip is required"; exit 1; }
	@if [ ! -x "$(SDKMANAGER)" ]; then \
		if [ -e "$(ANDROID_HOME)/cmdline-tools/latest" ]; then \
			echo "$(ANDROID_HOME)/cmdline-tools/latest exists but has no sdkmanager; move it away and re-run"; \
			exit 1; \
		fi && \
		mkdir -p "$(ANDROID_HOME)/cmdline-tools" && \
		tmp=$$(mktemp -d "$(ANDROID_HOME)/cmdline-tools.XXXXXX") && \
		curl -fsSL -o "$$tmp/tools.zip" "https://dl.google.com/android/repository/$(CMDLINE_TOOLS_ZIP)" && \
		echo "$(CMDLINE_TOOLS_SHA1)  $$tmp/tools.zip" | $(SHA1) -c - && \
		unzip -q "$$tmp/tools.zip" -d "$$tmp/unpacked" && \
		mv "$$tmp/unpacked/cmdline-tools" "$(ANDROID_HOME)/cmdline-tools/latest" && \
		rmdir "$$tmp/unpacked" && \
		rm -f "$$tmp/tools.zip" && \
		rmdir "$$tmp"; \
	fi
	(yes || true) | "$(SDKMANAGER)" --licenses > /dev/null
	"$(SDKMANAGER)" "platform-tools" "platforms;android-34" "build-tools;34.0.0" "ndk;$(ANDROID_NDK_VERSION)"

.PHONY: build-android
build-android: check-jdk generate assemble-android

.PHONY: assemble-android
assemble-android: check-jdk
	@test -d "$(ANDROID_HOME)/platforms/android-34" || { echo "Android SDK not found in $(ANDROID_HOME); run: make setup-android ANDROID_ACCEPT_LICENSES=yes"; exit 1; }
	@command -v $(GRADLE) >/dev/null 2>&1 || { echo "gradle 8.7 or newer (below 9) is required; set GRADLE=path"; exit 1; }
	@set -- $$($(GRADLE) --version 2>/dev/null | sed -n 's/^Gradle \([0-9]*\)\.\([0-9]*\).*/\1 \2/p'); \
		{ [ "$${1:-0}" -eq 8 ] && [ "$${2:-0}" -ge 7 ]; } || { echo "gradle 8.7 or newer (below 9) is required (found $${1:-none}.$${2:-})"; exit 1; }
	@if [ -f android/app/libs/hello.aar ]; then \
		if [ -n "$$(find hellomobile ../../mobilert ../../mobilegen -name '*.go' -newer android/app/libs/hello.aar | head -n 1)" ]; then \
			echo "warning: hello.aar is older than the Go sources; run make bind-android"; \
		fi; \
	else \
		echo "note: no hello.aar, so the app runs SampleBridge; run make bind-android to use the Go app"; \
	fi
	$(GRADLE) -p android --no-daemon :app:assembleDebug

.PHONY: bind-android
bind-android: check-jdk
	@test -d "$(ANDROID_NDK_HOME)" || { echo "Android NDK not found in $(ANDROID_NDK_HOME); run: make setup-android ANDROID_ACCEPT_LICENSES=yes"; exit 1; }
	GOBIN="$(TOOLS_BIN)" go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
	PATH="$(TOOLS_BIN):$$PATH" gomobile init
	mkdir -p android/app/libs
	PATH="$(TOOLS_BIN):$$PATH" gomobile bind -target=android/arm64,android/amd64 -androidapi 26 -javapkg=br.example.hello -o android/app/libs/hello.aar ./hellomobile

.PHONY: setup-ios
setup-ios:
	@[ "$(UNAME)" = Darwin ] || { echo "iOS builds need macOS with Xcode"; exit 1; }
	@command -v xcodebuild >/dev/null 2>&1 || { echo "install Xcode 15 or newer from the App Store, then run: sudo xcode-select -s /Applications/Xcode.app"; exit 1; }
	@major=$$(xcodebuild -version 2>/dev/null | sed -n 's/^Xcode \([0-9]*\).*/\1/p'); \
		[ -n "$$major" ] || { echo "xcodebuild is not usable; run: sudo xcode-select -s /Applications/Xcode.app"; exit 1; }; \
		[ "$$major" -ge 15 ] || { echo "Xcode 15 or newer is required (found $$major)"; exit 1; }
	@xcodebuild -showsdks 2>/dev/null | grep -Eq 'iphonesimulator(1[7-9]|[2-9][0-9])' || { echo "no iOS 17+ simulator SDK; run: xcodebuild -downloadPlatform iOS"; exit 1; }
	@echo "iOS toolchain ready"

.PHONY: bind-ios
bind-ios: setup-ios
	GOBIN="$(TOOLS_BIN)" go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
	PATH="$(TOOLS_BIN):$$PATH" gomobile init
	PATH="$(TOOLS_BIN):$$PATH" gomobile bind -target=ios -o ios/Hellomobile.xcframework ./hellomobile

.PHONY: build-ios
build-ios: generate setup-ios
	cd ios && xcodebuild -scheme HelloUI -destination 'generic/platform=iOS Simulator' build

.PHONY: build-mobile
build-mobile:
	$(MAKE) build-android
	$(MAKE) build-ios

DOCKER ?= docker
DOCKER_IMAGE ?= xango-android-build
DOCKER_RUN_FLAGS ?=
DOCKER_PLATFORM := linux/amd64
REPO_ROOT := $(shell cd ../.. && pwd)
SDK_STAMP = $(ANDROID_HOME)/.setup-android-34-$(ANDROID_NDK_VERSION)

.PHONY: docker-build-android
docker-build-android:
	$(DOCKER) build --platform $(DOCKER_PLATFORM) -t $(DOCKER_IMAGE) docker
	$(DOCKER) run --rm --init --platform $(DOCKER_PLATFORM) --user "$$(id -u):$$(id -g)" \
		-e ANDROID_ACCEPT_LICENSES="$(ANDROID_ACCEPT_LICENSES)" \
		-v "$(REPO_ROOT):/src" -w /src/examples/mobile-hello-demo \
		-v xango-android-sdk:/opt/android-sdk \
		-v xango-android-gradle:/cache/gradle \
		-v xango-android-go:/cache/go \
		-v xango-android-home:/cache/home \
		$(DOCKER_RUN_FLAGS) $(DOCKER_IMAGE) make container-build-android

.PHONY: container-sdk
container-sdk:
	@if [ ! -f "$(SDK_STAMP)" ]; then $(MAKE) setup-android && touch "$(SDK_STAMP)"; fi

.PHONY: container-build-android
container-build-android: container-sdk
	$(MAKE) generate
	$(MAKE) bind-android
	$(MAKE) assemble-android
	@echo "APK: examples/mobile-hello-demo/android/app/build/outputs/apk/debug/app-debug.apk"
