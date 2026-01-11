from queries.fetch_data import fetch_orders, fetch_trades, fetch_orders_by_ids
from orderbook.order_book import OrderBook


class ReplayEngine:
    def __init__(self, symbol):
        self.symbol = symbol

    def replay(self, start_time, end_time):
        order_book = OrderBook()

        # 1. Fetch trades in window
        trades = fetch_trades(self.symbol, start_time, end_time)

        # 2. Collect all order_ids referenced by trades
        trade_order_ids = set()
        for t in trades:
            trade_order_ids.add(t.buyer_order_id)
            trade_order_ids.add(t.seller_order_id)

        # 3. Fetch orders created in window
        window_orders = fetch_orders(self.symbol, start_time, end_time)

        # 4. Fetch orders referenced by trades (even if older)
        trade_orders = fetch_orders_by_ids(trade_order_ids)

        # 5. Merge and de-duplicate by order_id
        all_orders = {}
        for o in window_orders + trade_orders:
            all_orders[o.order_id] = o

        # 6. Build timeline
        events = []
        for o in all_orders.values():
            events.append(("order", o.order_time, o))
        for t in trades:
            events.append(("trade", t.trade_time, t))

        events.sort(key=lambda x: x[1])

        # 7. Replay
        for etype, _, obj in events:
            if etype == "order":
                order_book.add_order(obj)
            else:
                order_book.apply_trade(obj)

        return order_book
