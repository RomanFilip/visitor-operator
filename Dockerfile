# BUILD STAGE
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o app main.go

# RUN STAGE
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/app .
EXPOSE 8080
CMD ["./app"]