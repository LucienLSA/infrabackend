FROM golang:1.25 AS builder
WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct

COPY go.mod ./
COPY go.sum ./
RUN go mod download
COPY . .
ARG ARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${ARCH} go build -ldflags="-s -w" -o /app/bin/api ./cmd/api

# FROM alpine:latest
FROM ubuntu:22.04
ARG UBUNTU_SOURCE=http://mirrors.aliyun.com/
RUN sed -i "s@http://.*archive.ubuntu.com@${UBUNTU_SOURCE}@g" /etc/apt/sources.list  && \
    sed -i "s@http://.*security.ubuntu.com@${UBUNTU_SOURCE}@g" /etc/apt/sources.list && \
    apt-get update && \
    apt-get install -y vim supervisor
# RUN apt-get install -y vim supervisor
# 配置文件
COPY scripts/docker/supervisor/supervisord.conf /app/supervisor/supervisord.conf
COPY scripts/docker/supervisor/conf.d/*         /app/supervisor/conf.d/
WORKDIR /app
COPY --from=builder /app/bin/api /app/bin/api
COPY configs /app/configs
COPY resources /app/resources
ENV CONFIG_PATH=""
ENV AIDOC_HTTP_HOST="0.0.0.0"
ENV AIDOC_HTTP_PORT="3000"
EXPOSE 3000
# ENTRYPOINT ["/app/bin/api"]
COPY scripts/docker/startup.sh /app/startup.sh
ENTRYPOINT ["/app/startup.sh"]