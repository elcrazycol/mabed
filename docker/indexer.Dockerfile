FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY indexer/go.mod indexer/go.sum ./
RUN go mod download
COPY indexer/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/mabed-indexer ./cmd/mabed-indexer

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mabed-indexer /mabed-indexer
EXPOSE 8088
ENTRYPOINT ["/mabed-indexer"]
