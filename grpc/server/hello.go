package main

import (
	"context"

	"grpc/rpc/hello/pb/hello"
)

type HelloServer struct {
	hello.UnimplementedHelloGreeterServer
}

func (server *HelloServer) Greet(ctx context.Context, req *hello.HelloReq) (*hello.HelloResp, error) {
	return &hello.HelloResp{Greet: "hello " + req.Name + ", welcome."}, nil
}
