# market-replay/queries/fetch_data.py

from config.clickhouse import get_clickhouse_client
from models.order import Order
from models.trade import Trade


def fetch_orders(symbol, start_time, end_time):
    client = get_clickhouse_client()

    query = """
        SELECT
            segment,
            port_id,
            order_id,
            symbol,
            side,
            quantity,
            price,
            order_time,
            member_id
        FROM orders
        WHERE symbol = %(symbol)s
          AND order_time >= %(start)s
          AND order_time <= %(end)s
        ORDER BY order_time ASC
    """

    rows = client.execute(
        query,
        {
            "symbol": symbol,
            "start": start_time,
            "end": end_time,
        },
    )

    orders = []
    for r in rows:
        orders.append(
            Order(
                segment=r[0],
                port_id=r[1],
                order_id=r[2],
                symbol=r[3],
                side=r[4],
                quantity=r[5],
                price=r[6],
                order_time=r[7],
                member_id=r[8],
            )
        )

    return orders


def fetch_trades(symbol, start_time, end_time):
    client = get_clickhouse_client()

    query = """
        SELECT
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
            seller_member_id
        FROM trades
        WHERE symbol = %(symbol)s
          AND trade_time >= %(start)s
          AND trade_time <= %(end)s
        ORDER BY trade_time ASC
    """

    rows = client.execute(
        query,
        {
            "symbol": symbol,
            "start": start_time,
            "end": end_time,
        },
    )

    trades = []
    for r in rows:
        trades.append(
            Trade(
                segment=r[0],
                port_id=r[1],
                trade_id=r[2],
                order_id=r[3],
                buyer_order_id=r[4],
                seller_order_id=r[5],
                symbol=r[6],
                quantity=r[7],
                price=r[8],
                trade_time=r[9],
                buyer_member_id=r[10],
                seller_member_id=r[11],
            )
        )

    return trades


def fetch_orders_by_ids(order_ids):
    """
    Fetch orders by a list/set of order_ids.
    Used to load orders that participated in trades
    even if they were created outside the time window.
    """
    if not order_ids:
        return []

    client = get_clickhouse_client()

    query = """
        SELECT
            segment,
            port_id,
            order_id,
            symbol,
            side,
            quantity,
            price,
            order_time,
            member_id
        FROM orders
        WHERE order_id IN %(ids)s
    """

    rows = client.execute(
        query,
        {
            "ids": tuple(order_ids),
        },
    )

    orders = []
    for r in rows:
        orders.append(
            Order(
                segment=r[0],
                port_id=r[1],
                order_id=r[2],
                symbol=r[3],
                side=r[4],
                quantity=r[5],
                price=r[6],
                order_time=r[7],
                member_id=r[8],
            )
        )

    return orders
