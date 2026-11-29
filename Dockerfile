FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /azuber ./cmd/api

FROM alpine:3.22
COPY --from=build /azuber /usr/local/bin/azuber
USER nobody
HEALTHCHECK --interval=30s --start-period=10s --start-interval=2s CMD wget -qO /dev/null http://127.0.0.1:8080/healthz
CMD ["azuber"]
