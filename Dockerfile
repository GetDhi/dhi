FROM golang:1.26.1 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/dhi ./cmd/cms

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /out/dhi /usr/local/bin/dhi

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/dhi"]
