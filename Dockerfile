# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY *.go ./
COPY internal/ ./internal/
COPY migrations/ ./migrations/
COPY web/ ./web/
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" -o /out/workout-buddy .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 10001 buddy \
    && adduser -D -H -u 10001 -G buddy buddy \
    && mkdir -p /config /imports
WORKDIR /app
COPY --from=build /out/workout-buddy /app/workout-buddy
# The default routine. Mounting a directory over /config replaces it.
COPY --chmod=0444 routine.yaml /config/routine.yaml
ENV HTTP_ADDR=0.0.0.0:8080 \
    TZ=America/New_York \
    ROUTINE_PATH=/config/routine.yaml
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -q -T 3 -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/workout-buddy"]
