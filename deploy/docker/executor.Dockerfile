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
RUN apk add --no-cache ca-certificates git openssh-client \
    && adduser -D -u 65532 terrakube \
    && mkdir -p /workspace \
    && chown terrakube /workspace

COPY --from=hashicorp/terraform:1.9.8 /bin/terraform /usr/local/bin/terraform
COPY --from=ghcr.io/opentofu/opentofu:1.10.6 /usr/local/bin/tofu /usr/local/bin/tofu
COPY --from=build /out/terrakube /usr/local/bin/terrakube

USER 65532
# Terraform writes its plugin cache and CLI config under HOME.
ENV HOME=/workspace

ENTRYPOINT ["/usr/local/bin/terrakube"]
