package tlv

import (
	"encoding/binary"
	"math"
)

func DecodeHeader(buf []byte) (msgType byte, length uint16) {
	return buf[0], binary.BigEndian.Uint16(buf[1:3])
}

func DecodeOrder(p []byte, o *Order) {
	o.Segment = p[0]
	o.PortID = p[1]
	o.OrderID = binary.BigEndian.Uint64(p[2:10])
	copy(o.Symbol[:], p[10:26])
	o.Side = p[26]
	o.Quantity = binary.BigEndian.Uint32(p[27:31])
	o.Price = math.Float64frombits(binary.BigEndian.Uint64(p[31:39]))
	o.OrderTime = int64(binary.BigEndian.Uint64(p[39:47]))
	o.MemberID = binary.BigEndian.Uint32(p[47:51])
}

func DecodeTrade(p []byte, t *Trade) {
	t.Segment = p[0]
	t.PortID = p[1]
	t.TradeID = binary.BigEndian.Uint64(p[2:10])
	t.OrderID = binary.BigEndian.Uint64(p[10:18])
	copy(t.Symbol[:], p[18:34])
	t.Quantity = binary.BigEndian.Uint32(p[34:38])
	t.Price = math.Float64frombits(binary.BigEndian.Uint64(p[38:46]))
	t.TradeTime = int64(binary.BigEndian.Uint64(p[46:54]))
	t.BuyerMemberID = binary.BigEndian.Uint32(p[54:58])
	t.SellerMemberID = binary.BigEndian.Uint32(p[58:62])
}



