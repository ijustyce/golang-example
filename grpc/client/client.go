package main

import (
	"context"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding"

	"grpc/compress"
	"grpc/rpc/hello/pb/hello"
)

var helloClient hello.HelloGreeterClient

func main() {
	encoding.RegisterCompressor(&compress.GzipCompressor{})
	encoding.RegisterCompressor(&compress.ZstdCompressor{})
	encoding.RegisterCompressor(&compress.SnappyCompressor{})

	conn, err := grpc.NewClient("localhost:18080",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		//	设置全局的压缩方式
		grpc.WithDefaultCallOptions(grpc.UseCompressor("zstd")))
	if err != nil {
		panic(err)
	}

	helloClient = hello.NewHelloGreeterClient(conn)

	// 指定单次的压缩方式
	option := grpc.UseCompressor("gzip")
	resp, err := helloClient.Greet(context.Background(), &hello.HelloReq{Name: "chun"}, option)
	if err != nil {
		panic(err)
	}
	log.Println(resp.Greet)
}
