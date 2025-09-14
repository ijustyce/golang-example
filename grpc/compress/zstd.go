package compress

import (
	"io"

	"github.com/klauspost/compress/zstd"
)

// ZstdCompressor 实现gRPC Compressor接口
type ZstdCompressor struct{}

func (z *ZstdCompressor) Compress(w io.Writer) (io.WriteCloser, error) {
	encoder, err := zstd.NewWriter(w)
	if err != nil {
		return nil, err
	}
	return encoder, nil
}

func (z *ZstdCompressor) Decompress(r io.Reader) (io.Reader, error) {
	decoder, err := zstd.NewReader(r)
	if err != nil {
		return nil, err
	}
	return &zstdReadCloser{r: decoder}, nil
}

func (z *ZstdCompressor) Name() string {
	return "zstd"
}

type zstdReadCloser struct {
	r *zstd.Decoder
}

func (z *zstdReadCloser) Read(p []byte) (int, error) {
	return z.r.Read(p)
}

func (z *zstdReadCloser) Close() error {
	z.r.Close()
	return nil
}
