package segments

import "bse-rt/common/tlv"

type Generator func(buf []byte, portID byte, seq *uint64, now int64)

func Get(segmentID byte) Generator {
	switch segmentID {
	case tlv.SegmentDerivative:
		return Derivative
	case tlv.SegmentEquity:
		return Equity
	case tlv.SegmentCash:
		return Cash
	case tlv.SegmentCommodity:
		return Commodity
	default:
		panic("unknown segment")
	}
}
