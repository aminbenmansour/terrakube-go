# syntax=docker/dockerfile:1.7

# The executor image, unlike the API's distroless image, needs a shell, git and
# the Terraform/OpenTofu binaries because it runs untrusted configuration.
FROM golang:1.27-alpine AS build

ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w \
      -X github.com/aminbenmansour/terrakube-go/internal/version.Version=${VERSION} \
      -X github.com/aminbenmansour/terrakube-go/internal/version.Commit=${COMMIT} \
      -X github.com/aminbenmansour/terrakube-go/internal/version.Date=${DATE}" \
    -o /out/terrakube ./cmd/executor

FROM alpine:3.22

# git clones workspaces and module versions; ssh-client covers git@ remotes.
# Alpine has no groovy package, so GROOVY customScripts get a headless JRE and
# the pinned Apache Groovy distribution; the launcher is /opt/groovy/bin/groovy.
ARG GROOVY_VERSION=4.0.28
RUN apk add --no-cache ca-certificates git openssh-client openjdk21-jre-headless curl unzip \
    && curl -fsSL -o /tmp/groovy.zip \
        "https://archive.apache.org/dist/groovy/${GROOVY_VERSION}/distribution/apache-groovy-binary-${GROOVY_VERSION}.zip" \
    && unzip -q /tmp/groovy.zip -d /opt \
    && rm /tmp/groovy.zip \
    && ln -s "/opt/groovy-${GROOVY_VERSION}" /opt/groovy \
    && ln -s /opt/groovy/bin/groovy /usr/local/bin/groovy \
    && adduser -D -u 65532 terrakube \
    && mkdir -p /workspace \
    && chown terrakube /workspace

COPY --from=hashicorp/terraform:1.9.8 /bin/terraform /usr/local/bin/terraform
COPY --from=ghcr.io/opentofu/opentofu:1.10.6 /usr/local/bin/tofu /usr/local/bin/tofu
COPY --from=build /out/terrakube /usr/local/bin/terrakube

USER 65532
# Terraform writes its plugin cache and CLI config under HOME.
ENV HOME=/workspace
# The Groovy launcher reads GROOVY_HOME; PATH resolves `groovy` for the executor.
ENV GROOVY_HOME=/opt/groovy
ENV JAVA_HOME=/usr/lib/jvm/java-21-openjdk
ENV PATH=$PATH:/opt/groovy/bin

ENTRYPOINT ["/usr/local/bin/terrakube"]
