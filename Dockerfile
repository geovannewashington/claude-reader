# Stage 1: download the fonts.
FROM node:24-alpine AS fonts

COPY scripts/fetch-fonts.sh .
RUN sh fetch-fonts.sh /out


# Stage 2: build the binary.
FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /reader ./cmd/claude-reader
RUN mkdir /data


# Final image: no shell or package manager, and it runs as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /reader /reader
COPY --from=build --chown=nonroot:nonroot /data /data
COPY web /web
COPY --from=fonts /out /web

ENV ADDR=:42069 \
    DATA_FILE=/data/data.json \
    WEB_DIR=/web

ENTRYPOINT ["/reader"]
