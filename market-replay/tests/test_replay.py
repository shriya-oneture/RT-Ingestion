def test_empty_book():
    from orderbook.order_book import OrderBook
    book = OrderBook()
    assert book.top5() == ([], [])
# market-replay/tests/test_replay.py

from orderbook.order_book import OrderBook
from models.order import Order
from models.trade import Trade
from datetime import datetime


def test_basic_match():
    ob = OrderBook()

    # create fake orders
    o1 = Order(
        segment=1,
        port_id=4,
        order_id=1001,
        symbol="TCS",
        side=0,  # BUY
        quantity=100,
        price=103,
        order_time=datetime.now(),
        member_id=1,
    )

    o2 = Order(
        segment=1,
        port_id=4,
        order_id=1002,
        symbol="TCS",
        side=1,  # SELL
        quantity=100,
        price=102,
        order_time=datetime.now(),
        member_id=2,
    )

    ob.add_order(o1)
    ob.add_order(o2)

    # create fake trade
    t = Trade(
        segment=1,
        port_id=4,
        trade_id=5001,
        order_id=1001,
        buyer_order_id=1001,
        seller_order_id=1002,
        symbol="TCS",
        quantity=40,
        price=103,
        trade_time=datetime.now(),
        buyer_member_id=1,
        seller_member_id=2,
    )

    ob.apply_trade(t)

    assert ob.pending_orders[1001].quantity == 60
    assert ob.pending_orders[1002].quantity == 60

    print("Test passed: quantities reduced correctly")


if __name__ == "__main__":
    test_basic_match()
