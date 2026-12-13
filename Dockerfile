FROM node:22-alpine AS admin-builder
WORKDIR /admin
COPY admin/package.json admin/package-lock.json ./
RUN npm ci
COPY admin/ ./
COPY internal/locales/catalog.json /internal/locales/catalog.json
RUN npm run build

FROM golang:1.26.1 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=admin-builder /admin/dist ./admin/dist
RUN GOMAXPROCS=2 CGO_ENABLED=0 GOOS=linux go build -p 2 -o /out/dhi ./cmd/cms

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /out/dhi /usr/local/bin/dhi

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/dhi"]
