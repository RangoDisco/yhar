# Build the application from source
FROM --platform=$BUILDPLATFORM golang:1.27 AS gin-build-stage
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-X github.com/rangodisco/yhar/api/consts.Version=${VERSION}" -o /yhar-api ./cmd/

FROM gin-build-stage AS gin-dev
ENV GIN_MODE=debug
RUN go install github.com/air-verse/air@v1.68.0
RUN go install github.com/go-delve/delve/cmd/dlv@v1.28.0
# Run the air command in the directory where our code will live
WORKDIR /app
CMD ["air"]

# Deploy the application binary into a lean image
FROM alpine:3.21 AS gin-release
LABEL org.opencontainers.image.source="https://github.com/rangodisco/yhar"
COPY --from=gin-build-stage /yhar-api /yhar-api
ENV GIN_MODE=release
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/yhar-api"]
