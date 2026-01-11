
#"2026-01-09 08:12:59.758648514",
# market-replay/main.py

from replay.replay_engine import ReplayEngine

if __name__ == "__main__":
    symbol = "BANKNIFTY"

    start_time ="2026-01-10 08:11:03.073443849"
    end_time = "2026-01-10 08:11:15.073443849"

    engine = ReplayEngine(symbol)
    ob = engine.replay(start_time, end_time)

    print("\n--- PENDING BUY ---")
    for o in ob.get_pending_buy():
        print(o)

    print("\n--- PENDING SELL ---")
    for o in ob.get_pending_sell():
        print(o)

    print("\n--- TOP 5 BUY TRADES ---")
    for t in ob.top5_buy_trades():
        print(t)

    print("\n--- TOP 5 SELL TRADES ---")
    for t in ob.top5_sell_trades():
        print(t)

