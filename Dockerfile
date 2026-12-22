FROM node:24-alpine AS fonts
COPY fonts.sh .
RUN sh fonts.sh /out

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /reader . && mkdir /data

# Distroless: no shell or package manager, and it runs as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /reader /reader
COPY --from=build --chown=nonroot:nonroot /data /data
COPY static /static
COPY --from=fonts /out /static
ENV ADDR=:42069 DATA_FILE=/data/data.json STATIC_DIR=/static
ENTRYPOINT ["/reader"]
