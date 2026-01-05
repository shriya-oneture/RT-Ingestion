package segments

import (
	"math/rand"

	"bse-rt/common/tlv"
)

var equitySymbols = [][]byte{
	[]byte("RELIANCE"),
	[]byte("TCS"),
	[]byte("INFY"),
	[]byte("HDFCBANK"),
}

func Equity(buf []byte, portID byte, seq *uint64, now int64) {
	if *seq%10 < 7 {
		var o tlv.Order
		o.Segment = tlv.SegmentEquity
		o.PortID = portID
		o.OrderID = *seq
		copy(o.Symbol[:], equitySymbols[rand.Intn(len(equitySymbols))])
		o.Side = 'S'
		o.Quantity = uint32(rand.Intn(500) + 1)
		o.Price = 1500 + rand.Float64()*100
		o.OrderTime = now
		o.MemberID = 201

		tlv.EncodeOrder(buf, &o)
	} else {
		var t tlv.Trade
		t.Segment = tlv.SegmentEquity
		t.PortID = portID
		t.TradeID = *seq
		t.OrderID = *seq - 1  
		copy(t.Symbol[:], equitySymbols[rand.Intn(len(equitySymbols))])
		t.Quantity = uint32(rand.Intn(500) + 1)
		t.Price = 1500 + rand.Float64()*100
		t.TradeTime = now
		t.BuyerMemberID = 201
		t.SellerMemberID = 202

		tlv.EncodeTrade(buf, &t)
	}
	*seq++
}
