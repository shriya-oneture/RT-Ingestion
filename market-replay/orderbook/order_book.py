# market-replay/orderbook/order_book.py

from orderbook.matcher import apply_trade


class OrderBook:
    def __init__(self):
        self.pending_orders = {}   # order_id -> Order
        self.trades = []

    def add_order(self, order):
        self.pending_orders[order.order_id] = order

    def apply_trade(self, trade):
        apply_trade(self.pending_orders, trade)
        self.trades.append(trade)

    def _buyer_ids(self):
        return {t.buyer_order_id for t in self.trades}

    def _seller_ids(self):
        return {t.seller_order_id for t in self.trades}

    def get_pending_buy(self):
        """
        BUY side using buyer_order_id logic only.
        Returns Order objects.
        """
        buyer_ids = self._buyer_ids()

        buys = [
            o for o in self.pending_orders.values()
            if o.order_id in buyer_ids and o.quantity > 0
        ]

        return sorted(buys, key=lambda x: x.price, reverse=True)

    def get_pending_sell(self):
        """
        SELL side using seller_order_id logic only.
        Returns Order objects.
        """
        seller_ids = self._seller_ids()

        sells = [
            o for o in self.pending_orders.values()
            if o.order_id in seller_ids and o.quantity > 0
        ]

        return sorted(sells, key=lambda x: x.price)

    # def top5_buy_trades(self):
    #     buys = [t for t in self.trades if t.buyer_order_id]
    #     return sorted(buys, key=lambda x: x.price, reverse=True)[:5]

    # def top5_sell_trades(self):
    #     sells = [t for t in self.trades if t.seller_order_id]
    #     return sorted(sells, key=lambda x: x.price)[:5]
    def top5_buy_trades(self):
        buys = [t for t in self.trades if t.order_id == t.buyer_order_id]
        return sorted(buys, key=lambda x: x.trade_time, reverse=True)[:5]

    def top5_sell_trades(self):
        sells = [t for t in self.trades if t.order_id == t.seller_order_id]
        return sorted(sells, key=lambda x: x.trade_time, reverse=True)[:5]
