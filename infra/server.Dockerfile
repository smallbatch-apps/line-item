FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go/go.mod go/go.sum ./
RUN go mod download
COPY go/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/line-item-server ./cmd/line-item-server

FROM alpine:3.22
COPY --from=build /out/line-item-server /usr/local/bin/line-item-server
CMD ["line-item-server", "serve"]
