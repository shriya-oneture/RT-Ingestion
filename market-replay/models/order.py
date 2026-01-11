# market-replay/models/order.py

class Order:
    def __init__(
        self,
        segment,
        port_id,
        order_id,
        symbol,
        side,
        quantity,
        price,
        order_time,
        member_id,
    ):
        self.segment = segment
        self.port_id = port_id
        self.order_id = order_id
        self.symbol = symbol
        self.side = side
        self.quantity = quantity
        self.price = price
        self.order_time = order_time
        self.member_id = member_id

    def __repr__(self):
        return (
            f"Order(id={self.order_id}, "
            f"symbol={self.symbol}, "
            f"qty={self.quantity}, "
            f"price={self.price})"
        )
