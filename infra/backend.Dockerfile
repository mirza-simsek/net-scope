FROM golang:1.23.1-alpine AS build
RUN apk add --no-cache git gcc musl-dev libpcap-dev

ENV CGO_ENABLED=1 \
    GOOS=linux

WORKDIR /build
COPY go.* ./
RUN go mod download

COPY . .
RUN go build -ldflags "-s -w" -o netscope-backend ./api/cmd

FROM alpine
RUN apk add --no-cache tzdata ca-certificates libpcap
RUN rm -rf /var/cache/apk/*

WORKDIR /app
COPY --from=build /build/netscope-backend /app/netscope-backend
CMD ["/app/netscope-backend"]
