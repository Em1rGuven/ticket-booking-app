FROM golang:1.26.5-alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp .

FROM alpine:3.22.5
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=0 /app/myapp .
EXPOSE 50051
ENTRYPOINT ["./myapp"]
