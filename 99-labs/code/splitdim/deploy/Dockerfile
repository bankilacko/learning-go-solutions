FROM golang:1.27.2 AS builder

WORKDIR /src
COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o /splitdim ./main.go

FROM alpine:3.22

WORKDIR /app
COPY --from=builder /splitdim ./splitdim
COPY static ./static

EXPOSE 8080
ENTRYPOINT ["./splitdim"]
