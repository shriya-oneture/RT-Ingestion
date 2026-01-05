package segments

import (

	"bse-rt/common/tlv"
)

var cashSymbols = [][]byte{
	[]byte("USDINR"),
	[]byte("EURINR"),
}

func Cash(buf []byte, portID byte, seq *uint64, now int64) {
	if *seq%10 < 8 { // cash is more order-heavy
		var o tlv.Order
		o.Segment = tlv.SegmentCash
		o.PortID = portID
		o.OrderID = *seq
		copy(o.Symbol[:], cashSymbols[*seq%2])
		o.Side = 'B'
		o.Quantity = 100000
		o.Price = 82.50
		o.OrderTime = now
		o.MemberID = 301

		tlv.EncodeOrder(buf, &o)
	} else {
		var t tlv.Trade
		t.Segment = tlv.SegmentCash
		t.PortID = portID
		t.TradeID = *seq
		t.OrderID = *seq - 1  
		copy(t.Symbol[:], cashSymbols[*seq%2])
		t.Quantity = 100000
		t.Price = 82.50
		t.TradeTime = now
		t.BuyerMemberID = 301
		t.SellerMemberID = 302

		tlv.EncodeTrade(buf, &t)
	}
	*seq++
}
