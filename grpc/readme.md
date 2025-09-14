# grpc

## grpc API 生成
```shell
brew install protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

```shell
protoc -I ${GOPATH}/src -I ./proto --go_out=./rpc/hello/pb --go-grpc_out=./rpc/hello/pb ./proto/hello.proto
```

## 可参考博客：
1. https://www.kpromise.top/docs/golang/grpc/compress/