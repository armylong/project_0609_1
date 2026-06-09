FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o erp-system .

FROM alpine:3.18

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/erp-system .
COPY --from=builder /app/config/config.yaml ./config/config.yaml

RUN mkdir -p /app/data

EXPOSE 8080

CMD ["./erp-system"]
