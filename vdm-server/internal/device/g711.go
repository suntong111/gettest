package device

import "encoding/binary"

// encodeG711 把 16-bit little-endian PCM 编码为海康设备使用的 G711U 或 G711A。
func encodeG711(pcm []byte, codec int) []byte {
	encoded := make([]byte, len(pcm)/2)
	for index := range encoded {
		sample := int16(binary.LittleEndian.Uint16(pcm[index*2 : index*2+2]))
		if codec == 2 {
			encoded[index] = linearToALaw(sample)
		} else {
			encoded[index] = linearToULaw(sample)
		}
	}
	return encoded
}

// decodeG711 把设备回调的 G711 数据解码为前端 PCMPlayer 接受的 PCM。
func decodeG711(encoded []byte, codec int) []byte {
	pcm := make([]byte, len(encoded)*2)
	for index, value := range encoded {
		var sample int16
		if codec == 2 {
			sample = aLawToLinear(value)
		} else {
			sample = uLawToLinear(value)
		}
		binary.LittleEndian.PutUint16(pcm[index*2:index*2+2], uint16(sample))
	}
	return pcm
}

func linearToULaw(sample int16) byte {
	value := int(sample)
	mask := 0xFF
	if value < 0 {
		value = -value
		mask = 0x7F
	}
	if value > 32635 {
		value = 32635
	}
	value += 132
	segment := 0
	for threshold := 0x100; segment < 8 && value >= threshold; threshold <<= 1 {
		segment++
	}
	return byte(((segment << 4) | ((value >> (segment + 3)) & 0x0F)) ^ mask)
}

func uLawToLinear(value byte) int16 {
	value = ^value
	sign := value & 0x80
	exponent := (value >> 4) & 0x07
	mantissa := value & 0x0F
	sample := ((int(mantissa) << 3) + 132) << exponent
	sample -= 132
	if sign != 0 {
		sample = -sample
	}
	return int16(sample)
}

func linearToALaw(sample int16) byte {
	value := int(sample)
	mask := 0xD5
	if value < 0 {
		value = -value - 1
		mask = 0x55
	}
	if value > 32767 {
		value = 32767
	}
	segment := 0
	for threshold := 0x100; segment < 8 && value >= threshold; threshold <<= 1 {
		segment++
	}
	encoded := segment << 4
	if segment < 2 {
		encoded |= (value >> 4) & 0x0F
	} else {
		encoded |= (value >> (segment + 3)) & 0x0F
	}
	return byte(encoded ^ mask)
}

func aLawToLinear(value byte) int16 {
	value ^= 0x55
	sample := int(value&0x0F) << 4
	segment := int((value & 0x70) >> 4)
	switch segment {
	case 0:
		sample += 8
	case 1:
		sample += 0x108
	default:
		sample += 0x108
		sample <<= segment - 1
	}
	if value&0x80 == 0 {
		sample = -sample
	}
	return int16(sample)
}
