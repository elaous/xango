FROM golang:1.26-bookworm AS go

FROM gradle:8.7-jdk17
RUN apt-get update \
    && apt-get install -y --no-install-recommends make \
    && rm -rf /var/lib/apt/lists/*
COPY --from=go /usr/local/go /usr/local/go

ENV PATH=/usr/local/go/bin:$PATH \
    ANDROID_HOME=/opt/android-sdk \
    GRADLE_USER_HOME=/cache/gradle \
    GOPATH=/cache/go \
    GOCACHE=/cache/go/build \
    HOME=/cache/home \
    ANDROID_USER_HOME=/cache/home/.android \
    TOOLS_BIN=/cache/go/tools \
    JAVA_TOOL_OPTIONS=-Duser.home=/cache/home

# New volumes copy these modes, so the first --user can write.
RUN mkdir -p /opt/android-sdk /cache/gradle /cache/go /cache/home \
    && chmod 1777 /opt/android-sdk /cache/gradle /cache/go /cache/home
