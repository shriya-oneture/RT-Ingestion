package com.bse.rt.model;

public class Order {
    public byte segment;
    public byte portId;
    public long orderId;
    public String symbol;
    public byte side;
    public int quantity;
    public double price;
    public long orderTime;   // nanoseconds
    public int memberId;
}
