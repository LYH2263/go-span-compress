package spancompress
func Compress(src []byte) []byte {
	dst := src[:0]
	for _, b := range src { dst = append(dst, b^0x55) }
	return dst
}
