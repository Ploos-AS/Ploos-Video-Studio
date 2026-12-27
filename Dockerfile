FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal
RUN go mod download
RUN CGO_ENABLED=0 go build -trimpath -o /out/pvs ./cmd/pvs

FROM alpine:3.22
RUN apk add --no-cache ffmpeg
COPY --from=build /out/pvs /usr/local/bin/pvs
WORKDIR /workspace
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/pvs"]
CMD ["--help"]
