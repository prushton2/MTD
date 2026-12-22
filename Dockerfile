FROM golang:1.27.5-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /out/mtd .

FROM debian:trixie-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/mtd /usr/local/bin/mtd
# .env, appservice.yaml, mtd.db and cache/ are all read from here
WORKDIR /data
EXPOSE 9005 9006
# main.go only handles SIGINT, but docker stop sends SIGTERM
STOPSIGNAL SIGINT
CMD ["mtd"]