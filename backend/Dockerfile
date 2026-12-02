FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /api .

FROM alpine:3.22
RUN apk add --no-cache tzdata \
    && adduser -D -H appuser
ENV TZ=Asia/Bangkok
USER appuser
COPY --from=builder /api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
