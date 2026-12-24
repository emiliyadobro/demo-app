FROM --platform=$BUILDPLATFORM golang:1.26 AS builder
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags="-s -w -X main.version=${VERSION}" -o /out/demo-app .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/demo-app /demo-app
EXPOSE 8080
ENTRYPOINT ["/demo-app"]