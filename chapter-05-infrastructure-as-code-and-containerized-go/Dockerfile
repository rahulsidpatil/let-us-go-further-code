# syntax=docker/dockerfile:1
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/order-api ./cmd/order-api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/order-api /order-api
USER 65532:65532
ENTRYPOINT ["/order-api"]
