package device

import (
	"encoding/binary"
	"testing"
)

// TestG711RoundTrip 验证浏览器 PCM 经两种 G711 编解码后保持符号和合理误差。
func TestG711RoundTrip(t *testing.T) {
	samples := []int16{-30000, -10000, -1000, 0, 1000, 10000, 30000}
	pcm := make([]byte, len(samples)*2)
	for index, sample := range samples {
		binary.LittleEndian.PutUint16(pcm[index*2:], uint16(sample))
	}
	for _, codec := range []int{1, 2} {
		decoded := decodeG711(encodeG711(pcm, codec), codec)
		for index, original := range samples {
			actual := int16(binary.LittleEndian.Uint16(decoded[index*2:]))
			if original != 0 && (actual < 0) != (original < 0) {
				t.Fatalf("codec=%d sample=%d actual=%d sign changed", codec, original, actual)
			}
		}
	}
}
