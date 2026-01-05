package com.bse.rt.decode;

import com.bse.rt.model.Order;
import com.bse.rt.model.Trade;

import java.nio.ByteBuffer;
import java.nio.ByteOrder;

public final class TLVDecoder {

    public static final byte TYPE_ORDER = 1;
    public static final byte TYPE_TRADE = 2;

    public static byte messageType(byte[] buf) {
        return buf[0];
    }

    public static ByteBuffer payload(byte[] buf) {
        return ByteBuffer
                .wrap(buf, 3, buf.length - 3)
                .order(ByteOrder.BIG_ENDIAN);
    }

    public static Order decodeOrder(byte[] buf) {
        ByteBuffer p = payload(buf);
        Order o = new Order();

        o.segment = p.get();
        o.portId = p.get();
        o.orderId = p.getLong();

        byte[] sym = new byte[16];
        p.get(sym);
        o.symbol = new String(sym).trim();

        o.side = p.get();
        o.quantity = p.getInt();
        o.price = p.getDouble();
        o.orderTime = p.getLong();
        o.memberId = p.getInt();

        return o;
    }

    public static Trade decodeTrade(byte[] buf) {
        ByteBuffer p = payload(buf);
        Trade t = new Trade();

        t.segment = p.get();
        t.portId = p.get();
        t.tradeId = p.getLong();
        t.orderId = p.getLong();

        byte[] sym = new byte[16];
        p.get(sym);
        t.symbol = new String(sym).trim();

        t.quantity = p.getInt();
        t.price = p.getDouble();
        t.tradeTime = p.getLong();
        t.buyerMemberId = p.getInt();
        t.sellerMemberId = p.getInt();

        return t;
    }
}
