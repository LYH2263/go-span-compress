package spancompress_test
import ("bytes"; "testing"; "github.com/LYH2263/go-span-compress/internal/spancompress")
func TestCompressPreserves(t *testing.T) {
	src := []byte("abcdef")
	out := spancompress.Compress(src)
	if bytes.Equal(out, src) { t.Fatal("unchanged") }
	if len(out) != len(src) { t.Fatal("len") }
}
