# market-replay/config/clickhouse.py

from clickhouse_driver import Client


def get_clickhouse_client(
    host="localhost",
    port=9000,
    user="default",
    password="",
    database="bse_data",
):
    """
    Returns a ClickHouse client using clickhouse-driver.
    """
    return Client(
        host=host,
        port=port,
        user=user,
        password=password,
        database=database,
    )
