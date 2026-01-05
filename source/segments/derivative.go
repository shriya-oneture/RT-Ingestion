package segments

import (
	"math/rand"

	"bse-rt/common/tlv"
)

var derivSymbols = [][]byte{
	[]byte("BANKNIFTY"),
	[]byte("NIFTY"),
	[]byte("FINNIFTY"),
}

func Derivative(buf []byte, portID byte, seq *uint64, now int64) {
	if *seq%10 < 7 {
		var o tlv.Order
		o.Segment = tlv.SegmentDerivative
		o.PortID = portID
		o.OrderID = *seq
		copy(o.Symbol[:], derivSymbols[rand.Intn(len(derivSymbols))])
		o.Side = 'B'
		o.Quantity = 100
		o.Price = 45000 + rand.Float64()*100
		o.OrderTime = now
		o.MemberID = 101

		tlv.EncodeOrder(buf, &o)
	} else {
		var t tlv.Trade
		t.Segment = tlv.SegmentDerivative
		t.PortID = portID
		t.TradeID = *seq
		t.OrderID = *seq - 1  
		copy(t.Symbol[:], derivSymbols[rand.Intn(len(derivSymbols))])
		t.Quantity = 100
		t.Price = 45000 + rand.Float64()*100
		t.TradeTime = now
		t.BuyerMemberID = 101
		t.SellerMemberID = 202

		tlv.EncodeTrade(buf, &t)
	}
	*seq++
}
