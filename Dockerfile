FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates
WORKDIR /builder
COPY go.mod go.sum ./
RUN go mod download
COPY . .

#RUN go build -o blockwatcher cmd/blockwatcher/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/blockwatcher cmd/blockwatcher/main.go

FROM alpine:latest

WORKDIR /root
COPY --from=builder /builder/bin/blockwatcher .
COPY --from=builder /builder/frontend ./frontend
EXPOSE 8080

CMD ["./blockwatcher"]
