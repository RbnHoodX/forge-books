FROM golang:1.22-bookworm

RUN apt-get update && \
    apt-get install -y --no-install-recommends git curl patch python3 python3-pip && \
    pip3 install --break-system-packages pytest && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY . .
RUN go build ./...
