FROM golang:1.24-alpine AS build
WORKDIR /app

# Copy module files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY main.go ./
RUN go build -o app .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/app /app/app
EXPOSE 8080
CMD ["/app/app"]
