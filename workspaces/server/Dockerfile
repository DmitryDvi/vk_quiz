FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY workspaces/shared/go.mod workspaces/shared/go.sum ./workspaces/shared/
WORKDIR /app/workspaces/shared
RUN go mod download
WORKDIR /app/workspaces/server
COPY workspaces/server/go.mod workspaces/server/go.sum ./
RUN go mod download
WORKDIR /app
COPY workspaces/shared ./workspaces/shared
COPY workspaces/server ./workspaces/server
WORKDIR /app/workspaces/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server .

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/bin/server .
RUN mkdir -p /app/uploads
EXPOSE 8080
CMD ["./server"]
