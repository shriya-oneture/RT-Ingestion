package tlv

type Order struct {
	Segment   byte
	PortID    byte
	OrderID   uint64
	Symbol    [16]byte
	Side      byte
	Quantity  uint32
	Price     float64
	OrderTime int64
	MemberID  uint32
}

type Trade struct {
	Segment        byte
	PortID         byte
	TradeID        uint64
	OrderID        uint64
	Symbol         [16]byte
	Quantity       uint32
	Price          float64
	TradeTime      int64
	BuyerMemberID  uint32
	SellerMemberID uint32
}
