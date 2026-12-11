# The binary embeds templates, CSS, images, migrations, and the seed.
# The only thing that has to persist on the host is the SQLite file.
FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/site ./cmd/site

FROM debian:bookworm-slim
RUN useradd --system --create-home --home-dir /data site
COPY --from=build /out/site /usr/local/bin/site
USER site
WORKDIR /data
ENV ADDR=:8080 \
    DB_PATH=/data/site.db \
    SITE_URL=https://jseubanks.com \
    LOG_LEVEL=info
EXPOSE 8080
ENTRYPOINT ["site"]
