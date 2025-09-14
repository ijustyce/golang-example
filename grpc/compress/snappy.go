package compress

import (
	"io"

	"github.com/golang/snappy"
)

// SnappyCompressor 实现gRPC的Compressor接口
type SnappyCompressor struct{}

// Compress 返回一个io.WriteCloser，用于压缩写入的数据
func (s *SnappyCompressor) Compress(w io.Writer) (io.WriteCloser, error) {
	// Snappy的Writer直接包装目标Writer，无需额外处理
	return snappy.NewBufferedWriter(w), nil
}

// Decompress 返回一个io.ReadCloser，用于解压读取的数据
func (s *SnappyCompressor) Decompress(r io.Reader) (io.Reader, error) {
	// Snappy的Reader实现了io.Reader，直接包装即可
	return &snappyReadCloser{r: snappy.NewReader(r)}, nil
}

func (s *SnappyCompressor) Name() string {
	// Snappy的Reader实现了io.Reader，直接包装即可
	return "snappy"
}

// snappyReadCloser 包装snappy.Reader，实现io.ReadCloser（Snappy的Reader无需关闭）
type snappyReadCloser struct {
	r io.Reader
}

func (s *snappyReadCloser) Read(p []byte) (n int, err error) {
	return s.r.Read(p)
}

func (s *snappyReadCloser) Close() error {
	return nil // Snappy的Reader无需显式关闭
}
