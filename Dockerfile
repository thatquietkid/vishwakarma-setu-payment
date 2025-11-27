FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates postgresql-client bash
WORKDIR /root/
COPY --from=builder /app/main .
COPY scripts/init_db.sh ./init_db.sh
RUN chmod +x ./init_db.sh
EXPOSE 1327
CMD ["/bin/sh", "-c", "./init_db.sh && ./main"]