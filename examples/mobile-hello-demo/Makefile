# mobile-hello-demo: one xango component, emitted as Compose and SwiftUI source.
#
#   make generate        regenerate hello.xg.go and the Kotlin and Swift sources
#   make setup-android   install the Android SDK (needs ANDROID_ACCEPT_LICENSES=yes)
#   make build-android   assemble the debug APK
#   make setup-ios       check Xcode and the iOS simulator runtime (macOS only)
#   make build-ios       build the Swift package for the iOS simulator (macOS only)

ANDROID_HOME ?= $(HOME)/Android/Sdk
export ANDROID_HOME
ANDROID_ACCEPT_LICENSES ?=
GRADLE ?= gradle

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
	cd ../.. && go test ./examples/mobile-hello-demo/...

.PHONY: setup-android
setup-android:
	@command -v java >/dev/null 2>&1 || { echo "a JDK 17 or newer is required"; exit 1; }
	@if [ "$(ANDROID_ACCEPT_LICENSES)" != yes ]; then \
		echo "Installing the Android SDK means accepting Google's licences (https://developer.android.com/studio/terms)."; \
		echo "Re-run with ANDROID_ACCEPT_LICENSES=yes to accept them."; \
		exit 1; \
	fi
	@if [ ! -x "$(SDKMANAGER)" ]; then \
		mkdir -p "$(ANDROID_HOME)/cmdline-tools" && \
		curl -fsSL -o "$(ANDROID_HOME)/cmdline-tools.zip" "https://dl.google.com/android/repository/$(CMDLINE_TOOLS_ZIP)" && \
		echo "$(CMDLINE_TOOLS_SHA1)  $(ANDROID_HOME)/cmdline-tools.zip" | $(SHA1) -c - && \
		unzip -q "$(ANDROID_HOME)/cmdline-tools.zip" -d "$(ANDROID_HOME)/cmdline-tools.unpack" && \
		mv "$(ANDROID_HOME)/cmdline-tools.unpack/cmdline-tools" "$(ANDROID_HOME)/cmdline-tools/latest" && \
		rmdir "$(ANDROID_HOME)/cmdline-tools.unpack" && \
		rm -f "$(ANDROID_HOME)/cmdline-tools.zip"; \
	fi
	(yes || true) | "$(SDKMANAGER)" --licenses > /dev/null
	"$(SDKMANAGER)" "platform-tools" "platforms;android-34" "build-tools;34.0.0"

.PHONY: build-android
build-android: generate
	@test -d "$(ANDROID_HOME)/platforms/android-34" || { echo "Android SDK not found in $(ANDROID_HOME); run: make setup-android ANDROID_ACCEPT_LICENSES=yes"; exit 1; }
	@command -v $(GRADLE) >/dev/null 2>&1 || { echo "gradle 8.7 or newer is required (set GRADLE=path)"; exit 1; }
	$(GRADLE) -p android --no-daemon :app:assembleDebug

.PHONY: setup-ios
setup-ios:
	@[ "$(UNAME)" = Darwin ] || { echo "iOS builds need macOS with Xcode"; exit 1; }
	@command -v xcodebuild >/dev/null 2>&1 || { echo "install Xcode 15 or newer from the App Store, then run: sudo xcode-select -s /Applications/Xcode.app"; exit 1; }
	@major=$$(xcodebuild -version | sed -n 's/^Xcode \([0-9]*\).*/\1/p'); \
		[ "$${major:-0}" -ge 15 ] || { echo "Xcode 15 or newer is required (found $${major:-none})"; exit 1; }
	@xcrun simctl list runtimes | grep -q 'iOS 1[7-9]\|iOS [2-9][0-9]' || { echo "no iOS 17+ simulator runtime; run: xcodebuild -downloadPlatform iOS"; exit 1; }
	@echo "iOS toolchain ready"

.PHONY: build-ios
build-ios: generate setup-ios
	cd ios && xcodebuild -scheme HelloUI -destination 'generic/platform=iOS Simulator' build
