package spancompress
func Compress(src []byte) []byte {
	dst := make([]byte, len(src))
	n := copy(dst, src)
	for i := 0; i < n; i++ { dst[i] = src[i] ^ 0x55 }
	return dst[:n]
}
