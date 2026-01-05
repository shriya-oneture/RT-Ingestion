package decoder

import (
	"bse-rt/common/tlv"
)

func Process(buf []byte, onFrame func([]byte)) int {
	offset := 0

	for {
		if len(buf[offset:]) < tlv.HeaderSize {
			break
		}

		length := int(buf[offset+1])<<8 | int(buf[offset+2])
		size := tlv.HeaderSize + length

		if len(buf[offset:]) < size {
			break
		}

		onFrame(buf[offset : offset+size])
		offset += size
	}

	return offset
}

