package main

import (
	"net"

	"google.golang.org/grpc"

	"grpc/compress"
	"grpc/rpc/hello/pb/hello"

	"google.golang.org/grpc/encoding"
)

func main() {
	encoding.RegisterCompressor(&compress.GzipCompressor{})
	encoding.RegisterCompressor(&compress.ZstdCompressor{})
	encoding.RegisterCompressor(&compress.SnappyCompressor{})

	server := grpc.NewServer(
		grpc.InitialWindowSize(10*1024*1024),
		grpc.InitialConnWindowSize(10*1024*1024),
	)

	grpcServer := &HelloServer{}
	hello.RegisterHelloGreeterServer(server, grpcServer)

	listener, err := net.Listen("tcp", ":18080")
	if err != nil {
		panic(err)
	}

	err = server.Serve(listener)
	if err != nil {
		panic(err)
	}
}
