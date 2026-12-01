FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY main.go .
RUN mkdir -p /out && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/palindrome main.go

# Required variant-6 runtime: Distroless base.
FROM gcr.io/distroless/base-debian12:nonroot AS runtime-base
WORKDIR /
COPY --from=builder /out/palindrome /palindrome
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/palindrome", "-healthcheck"]
ENTRYPOINT ["/palindrome"]

# Comparison target: static is smaller and suitable for a fully static binary.
FROM gcr.io/distroless/static-debian12:nonroot AS runtime-static
WORKDIR /
COPY --from=builder /out/palindrome /palindrome
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/palindrome", "-healthcheck"]
ENTRYPOINT ["/palindrome"]

FROM runtime-base AS final
