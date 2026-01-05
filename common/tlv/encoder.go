package tlv

import (
	"encoding/binary"
	"math"
)

func EncodeOrder(buf []byte, o *Order) {
	// Frame header
	buf[0] = MsgTypeOrder
	binary.BigEndian.PutUint16(buf[1:3], PayloadSize)

	p := buf[3:] // payload start

	p[0] = o.Segment
	p[1] = o.PortID

	binary.BigEndian.PutUint64(p[2:10], o.OrderID)
	copy(p[10:26], o.Symbol[:])

	p[26] = o.Side
	binary.BigEndian.PutUint32(p[27:31], o.Quantity)
	binary.BigEndian.PutUint64(p[31:39], math.Float64bits(o.Price))
	binary.BigEndian.PutUint64(p[39:47], uint64(o.OrderTime))
	binary.BigEndian.PutUint32(p[47:51], o.MemberID)

	// rest is reserved / zeroed by caller
}

func EncodeTrade(buf []byte, t *Trade) {
	buf[0] = MsgTypeTrade
	binary.BigEndian.PutUint16(buf[1:3], PayloadSize)

	p := buf[3:]

	p[0] = t.Segment
	p[1] = t.PortID

	binary.BigEndian.PutUint64(p[2:10], t.TradeID)
	binary.BigEndian.PutUint64(p[10:18], t.OrderID)
	copy(p[18:34], t.Symbol[:])

	binary.BigEndian.PutUint32(p[34:38], t.Quantity)
	binary.BigEndian.PutUint64(p[38:46], math.Float64bits(t.Price))
	binary.BigEndian.PutUint64(p[46:54], uint64(t.TradeTime))
	binary.BigEndian.PutUint32(p[54:58], t.BuyerMemberID)
	binary.BigEndian.PutUint32(p[58:62], t.SellerMemberID)
}
