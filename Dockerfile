FROM golang:1.26-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o find-j-word .

FROM alpine:latest
RUN apk add --no-cache ca-certificates
COPY --from=builder /build/find-j-word /usr/local/bin/find-j-word
ENTRYPOINT ["find-j-word"]
