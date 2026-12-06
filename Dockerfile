FROM golang:1.25-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o main .

FROM alpine:3.22

WORKDIR /www
COPY --from=builder /build/main ./
COPY --from=builder /build/public/ ./public/
COPY --from=builder /build/resources/ ./resources/

# Config comes from env vars, no .env file in the image.
ENV APP_ENV=production APP_HOST=0.0.0.0
EXPOSE 3000

# Schema lives in supabase/migrations and is applied by Supabase, not by the app.
CMD ["./main"]
