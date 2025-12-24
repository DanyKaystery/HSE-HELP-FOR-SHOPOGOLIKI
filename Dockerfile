# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /src

RUN apk add --no-cache git ca-certificates && update-ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG CMD_PATH
RUN test -n "$CMD_PATH"
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app ./${CMD_PATH}

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && update-ca-certificates
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
