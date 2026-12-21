ARG GO_VERSION=1.26
FROM golang:${GO_VERSION} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}" \
    -o /out/planning-poker .

FROM debian:bookworm-slim AS datadir
RUN mkdir -p /data && touch /data/.keep && chown -R 65532:65532 /data

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/planning-poker /app/planning-poker
COPY --from=datadir --chown=65532:65532 /data /data
USER nonroot:nonroot
EXPOSE 8080
ENV PP_ADDR=:8080 \
    PP_DB_PATH=/data/planning-poker.db
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/app/planning-poker", "healthcheck"]
ENTRYPOINT ["/app/planning-poker"]
