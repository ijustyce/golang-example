package compress

import (
	"compress/gzip"
	"io"
)

// GzipCompressor 实现gRPC Compressor接口
type GzipCompressor struct{}

func (g *GzipCompressor) Compress(w io.Writer) (io.WriteCloser, error) {
	return gzip.NewWriter(w), nil
}

func (g *GzipCompressor) Decompress(r io.Reader) (io.Reader, error) {
	return gzip.NewReader(r)
}

func (g *GzipCompressor) Name() string {
	return "gzip"
}
