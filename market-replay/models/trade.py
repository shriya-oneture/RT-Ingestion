# market-replay/models/trade.py

class Trade:
    def __init__(
        self,
        segment,
        port_id,
        trade_id,
        order_id,
        buyer_order_id,
        seller_order_id,
        symbol,
        quantity,
        price,
        trade_time,
        buyer_member_id,
        seller_member_id,
    ):
        self.segment = segment
        self.port_id = port_id
        self.trade_id = trade_id
        self.order_id = order_id
        self.buyer_order_id = buyer_order_id
        self.seller_order_id = seller_order_id
        self.symbol = symbol
        self.quantity = quantity
        self.price = price
        self.trade_time = trade_time
        self.buyer_member_id = buyer_member_id
        self.seller_member_id = seller_member_id

    def __repr__(self):
        return (
            f"Trade(id={self.trade_id}, "
            f"symbol={self.symbol}, "
            f"qty={self.quantity}, "
            f"price={self.price}, "
            f"buyer={self.buyer_order_id}, "
            f"seller={self.seller_order_id})"
        )
