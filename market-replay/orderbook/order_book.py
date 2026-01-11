# market-replay/orderbook/order_book.py

from orderbook.matcher import apply_trade


class OrderBook:
    def __init__(self):
        # order_id -> Order
        self.pending_orders = {}

        # store trades for summary
        self.trades = []

    def add_order(self, order):
        """
        Add a new order into pending book.
        """
        self.pending_orders[order.order_id] = order

    def apply_trade(self, trade):
        """
        Apply a trade:
        - reduce quantities using matcher
        - store trade for summary
        """
        apply_trade(self.pending_orders, trade)
        self.trades.append(trade)

    def _buyer_ids(self):
        return {t.buyer_order_id for t in self.trades}

    def _seller_ids(self):
        return {t.seller_order_id for t in self.trades}

    def get_pending_buy(self):
        """
        Pending BUY orders are those whose order_id has appeared
        as buyer_order_id in any trade.
        Sorted by price desc.
        """
        buyer_ids = self._buyer_ids()
        buys = [
            o for o in self.pending_orders.values()
            if o.order_id in buyer_ids
        ]
        return sorted(buys, key=lambda x: x.price, reverse=True)

    def get_pending_sell(self):
        """
        Pending SELL orders are those whose order_id has appeared
        as seller_order_id in any trade.
        Sorted by price asc.
        """
        seller_ids = self._seller_ids()
        sells = [
            o for o in self.pending_orders.values()
            if o.order_id in seller_ids
        ]
        return sorted(sells, key=lambda x: x.price)

    def top5_buy_trades(self):
        """
        Trades with buyer_order_id.
        Sorted by price desc.
        """
        buys = [t for t in self.trades if t.buyer_order_id]
        return sorted(buys, key=lambda x: x.price, reverse=True)[:5]

    def top5_sell_trades(self):
        """
        Trades with seller_order_id.
        Sorted by price asc.
        """
        sells = [t for t in self.trades if t.seller_order_id]
        return sorted(sells, key=lambda x: x.price)[:5]
