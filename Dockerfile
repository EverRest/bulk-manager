# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build

RUN apk add --no-cache git ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-s -w -X m-bulk-manager-go/pkg/version.Version=${VERSION}" \
    -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-s -w -X m-bulk-manager-go/pkg/version.Version=${VERSION}" \
    -o /out/worker ./cmd/worker

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/api /usr/local/bin/m-bulk-manager-api
COPY --from=build /out/worker /usr/local/bin/m-bulk-manager-worker

USER nonroot:nonroot

EXPOSE 8012

CMD ["/usr/local/bin/m-bulk-manager-api"]
