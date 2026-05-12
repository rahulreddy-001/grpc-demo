package main

import (
	"context"
	"fmt"
	"grpc-demo/message"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("invalid number of arguments")
	}
	kind := os.Args[1]
	switch kind {
	case "server":
		log.Println("running server")
		runServer()
	case "client":
		log.Println("running client")
		runClient()
	default:
		log.Println("invalid option, available options client, server")
	}
}

func runServer() {
	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", 8088))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	var opts []grpc.ServerOption
	grpcServer := grpc.NewServer(opts...)

	s := &message.SampleRequestServerImpl{}
	message.RegisterSampleRequestServer(grpcServer, s)
	log.Println("started grpc at 8088")
	grpcServer.Serve(lis)
}

func runClient() {
	conn, err := grpc.NewClient("127.0.0.1:8088", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("fail to dial: %v", err)
	}
	defer conn.Close()
	client := message.NewSampleRequestClient(conn)
	response, err := client.SendHelloRequest(context.Background(), &message.HelloRequest{
		Message: "Hi from client!!!",
	})
	if err != nil {
		log.Fatalf("error from grpc client: %v", err)
	}
	log.Printf("Message from server: Status %d, Message: %s\n", response.Status, response.Message)
}
