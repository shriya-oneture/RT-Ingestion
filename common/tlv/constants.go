package tlv

const (
	// Message Types
	MsgTypeOrder byte = 1
	MsgTypeTrade byte = 2

	// Segments
	SegmentDerivative byte = 1
	SegmentEquity     byte = 2
	SegmentCash       byte = 3
	SegmentCommodity  byte = 4

	// Sizes
	HeaderSize  = 3              // 1 (type) + 2 (length)
	PayloadSize = 200       // fixed payload
	FrameSize   = HeaderSize + PayloadSize
)
