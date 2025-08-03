package main

import (
	pb "grpc-chat/chat"
	"io"
	"log"
	"net"
	"sync"

	"google.golang.org/grpc"
)

// Server struct holds the state for chat room
type server struct {
	pb.UnimplementedChatServiceServer

	// A map to stoere active client streams. The key is  stream itself and value is a channel to send messages to that specific client.
	streams map[pb.ChatService_ChatServer]chan *pb.ChatMessage
	mu      sync.RWMutex // to protect access to the streams map.
}

// this func adds a new client stream and its channel to the map
func (s *server) addClient(stream pb.ChatService_ChatServer, ch chan *pb.ChatMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.streams[stream] = ch
}

// removes a client form the stream map
func (s *server) removeClient(stream pb.ChatService_ChatServer) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	close(s.streams[stream])
	delete(s.streams, stream)
}

// broadcastMessage  sends a message to all connected clients
func (s *server) broadcastMessage(msg *pb.ChatMessage) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, ch := range s.streams {
		ch <- msg
	}
}

// Declares a method on the type *server (pointer to server). In Go, this means the function is associated with the server struct, so it can access or modify the fields of a server instance via the receiver s.
func (s *server) Chat(stream pb.ChatService_ChatServer) error {
	log.Println("Client connected")
	// channel for client to receive messages.
	clientChan := make(chan *pb.ChatMessage)
	s.addClient(stream, clientChan)
	defer s.removeClient(stream)

	// go routine to receive messages from the client

	go func() {
		for {
			in, err := stream.Recv()
			if err == io.EOF { //client closed the stream
				return

			}
			if err != nil {
				log.Printf("Error receiving from client : %v", err)
				return
			}
			log.Printf("Received a message from %s: %s", in.User, in.Message)
			s.broadcastMessage(in)
		}

	}()

	// send messages from other clients to this client
	for {
		select {
		case msg := <-clientChan:
			if err := stream.Send(msg); err != nil {
				log.Printf("Error sending the client: %v", err)
				return err
			}
		case <-stream.Context().Done():
			log.Println("Client disconnected")
			return nil
		}
	}
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	// Creates a new gRPC server instance s. This server will handle incoming gRPC connections and dispatch calls to registered services.
	s := grpc.NewServer()
	chatServer := &server{
		streams: make(map[pb.ChatService_ChatServer]chan *pb.ChatMessage),
	}
	pb.RegisterChatServiceServer(s, chatServer)
	log.Println("gRPC server listening at port:50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
