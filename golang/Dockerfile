FROM golang:1.23 AS builder
WORKDIR /app

COPY go.mod go.sum* ./
COPY . .
# go.sum is generated here if it is missing; commit it after running
# `go mod tidy` locally to make builds reproducible.
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o app

FROM alpine:3.20
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/
COPY --from=builder /app/app .
EXPOSE 4000
CMD ["./app"]
