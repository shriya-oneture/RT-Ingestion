package com.bse.rt.model;

public class Trade {
    public byte segment;
    public byte portId;
    public long tradeId;
    public long orderId;
    public String symbol;
    public int quantity;
    public double price;
    public long tradeTime;   // nanoseconds
    public int buyerMemberId;
    public int sellerMemberId;
}
