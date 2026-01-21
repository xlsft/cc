FROM golang:alpine AS builder

WORKDIR /build
COPY . .
RUN go build --ldflags "-s -w" -o /build/app ./cmd/app

FROM alpine:latest
WORKDIR /runtime

COPY --from=builder /build/app /runtime/app
COPY --from=builder /build/views/ /runtime/views

ENTRYPOINT ["/runtime/app"]