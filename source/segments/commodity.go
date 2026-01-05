package segments

import (
	"math/rand"

	"bse-rt/common/tlv"
)

var commoditySymbols = [][]byte{
	[]byte("GOLD"),
	[]byte("SILVER"),
	[]byte("CRUDEOIL"),
}

func Commodity(buf []byte, portID byte, seq *uint64, now int64) {
	if *seq%10 < 6 {
		var o tlv.Order
		o.Segment = tlv.SegmentCommodity
		o.PortID = portID
		o.OrderID = *seq
		copy(o.Symbol[:], commoditySymbols[rand.Intn(len(commoditySymbols))])
		o.Side = 'S'
		o.Quantity = uint32(rand.Intn(10) + 1)
		o.Price = 60000 + rand.Float64()*500
		o.OrderTime = now
		o.MemberID = 401

		tlv.EncodeOrder(buf, &o)
	} else {
		var t tlv.Trade
		t.Segment = tlv.SegmentCommodity
		t.PortID = portID
		t.TradeID = *seq
		t.OrderID = *seq - 1  
		copy(t.Symbol[:], commoditySymbols[rand.Intn(len(commoditySymbols))])
		t.Quantity = uint32(rand.Intn(10) + 1)
		t.Price = 60000 + rand.Float64()*500
		t.TradeTime = now
		t.BuyerMemberID = 401
		t.SellerMemberID = 402

		tlv.EncodeTrade(buf, &t)
	}
	*seq++
}
