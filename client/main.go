package main

import (
	"bufio"
	"context"
	"fmt"
	pb "grpc-chat/chat" // Import the generated protobuf Go package for ChatService
	"io"
	"log"
	"os"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Ensure the user provides a username as a command-line argument
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <username>")
	}
	username := os.Args[1] // Grab the username from command-line args

	// Dial the gRPC server running locally on port 50051 with insecure credentials (no TLS)
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	// Close the connection when this main function exits
	defer conn.Close()

	// Create a new client for the ChatService
	client := pb.NewChatServiceClient(conn)

	// Open a bidirectional streaming connection with the Chat method
	stream, err := client.Chat(context.Background())
	if err != nil {
		log.Fatalf("could not open stream: %v", err)
	}

	// Spawn a goroutine that will keep receiving messages from the server
	go func() {
		for {
			// Block until a message arrives or stream closes
			in, err := stream.Recv()
			if err == io.EOF {
				// Server closed the stream gracefully
				log.Println("Server closed the connection.")
				return // Exit the goroutine cleanly
			}
			if err != nil {
				log.Fatalf("Failed to receive a message: %v", err)
			}

			// If the incoming message is NOT from this user, print it
			if in.User != username {
				fmt.Printf("\n%s: %s\n> ", in.User, in.Message)
			}
		}
	}()

	// Create a reader to get user input from the command line
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("> ") // Print the prompt to the console

	// Main loop: read user input and send messages to the server
	for {
		// Read a full line of text entered by the user
		text, _ := reader.ReadString('\n')
		// Trim space and newline characters
		text = strings.TrimSpace(text)

		// Only send if user actually typed something
		if text != "" {
			// Send the message along with the username over the stream
			if err := stream.Send(&pb.ChatMessage{User: username, Message: text}); err != nil {
				log.Fatalf("Failed to send a message: %v", err)
			}
			// Re-print the prompt for the next input
			fmt.Print("> ")
		}
	}
}
