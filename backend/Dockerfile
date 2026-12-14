FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=secret,id=build_ca \
    if [ -f /run/secrets/build_ca ]; then export SSL_CERT_FILE=/run/secrets/build_ca; fi && go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/ ./cmd/api ./cmd/migrate

FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/ /app/
EXPOSE 8080
USER nobody
ENTRYPOINT ["/app/api"]
