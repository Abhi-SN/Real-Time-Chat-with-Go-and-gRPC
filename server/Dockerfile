
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install prerequisites
RUN apk add --no-cache protobuf-dev
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2

COPY . .

# Generate the gRPC code into the 'chat' directory, just like the local command.
RUN protoc --proto_path=chat --go_out=chat --go_opt=paths=source_relative \
    --go-grpc_out=chat --go-grpc_opt=paths=source_relative \
    chat/chat.proto

# change the working directory to the server folder to run the build commands.
WORKDIR /app/server


RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server-app .

# --- Final Image ---
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/server-app .
EXPOSE 50051
CMD ["./server-app"]
