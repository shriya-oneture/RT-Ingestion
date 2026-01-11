# market-replay/orderbook/matcher.py

def apply_trade(pending_orders, trade):
    """
    pending_orders: dict[order_id -> Order]
    trade: Trade object

    This function:
    - finds buyer_order_id and seller_order_id in pending_orders
    - subtracts trade.quantity
    - DOES NOT delete orders even if quantity becomes 0
    """

    qty = trade.quantity

    # Buyer side
    buy_id = trade.buyer_order_id
    if buy_id in pending_orders:
        order = pending_orders[buy_id]
        order.quantity -= qty
        if order.quantity < 0:
            order.quantity = 0

    # Seller side
    sell_id = trade.seller_order_id
    if sell_id in pending_orders:
        order = pending_orders[sell_id]
        order.quantity -= qty
        if order.quantity < 0:
            order.quantity = 0
