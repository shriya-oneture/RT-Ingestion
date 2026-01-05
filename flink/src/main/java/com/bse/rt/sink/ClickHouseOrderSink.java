package com.bse.rt.sink;

import com.bse.rt.model.Order;
import org.apache.flink.configuration.Configuration;
import org.apache.flink.streaming.api.functions.sink.RichSinkFunction;

import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.BlockingQueue;
import java.util.concurrent.LinkedBlockingQueue;
import java.util.concurrent.TimeUnit;

public class ClickHouseOrderSink extends RichSinkFunction<Order> {

    private static final int BATCH_SIZE = 10000;
    private static final long FLUSH_INTERVAL_MS = 500;

    private transient BlockingQueue<Order> queue;
    private transient volatile boolean running;
    private transient Thread writerThread;

    private transient Connection conn;
    private transient PreparedStatement ps;

    @Override
    public void open(Configuration parameters) throws Exception {
         Class.forName("com.clickhouse.jdbc.ClickHouseDriver");

        queue = new LinkedBlockingQueue<>(100_000);
        running = true;

        conn = DriverManager.getConnection(
            "jdbc:clickhouse://localhost:8123/bse?compress=1"
        );

        ps = conn.prepareStatement(
            "INSERT INTO orders " +
            "(segment, port_id, order_id, symbol, side, quantity, price, order_time, member_id) " +
            "VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)"
        );

        writerThread = new Thread(this::writerLoop, "ch-order-writer");
        writerThread.setDaemon(true);
        writerThread.start();
    }

    @Override
    public void invoke(Order o, Context ctx) {
        if (o == null || o.symbol == null) return;
        queue.offer(o); // non-blocking
    }

    private void writerLoop() {
        List<Order> batch = new ArrayList<>(BATCH_SIZE);
        long lastFlush = System.currentTimeMillis();

        try {
            while (running) {

                Order o = queue.poll(100, TimeUnit.MILLISECONDS);
                if (o != null) batch.add(o);

                long now = System.currentTimeMillis();
                if (batch.size() >= BATCH_SIZE ||
                    (!batch.isEmpty() && now - lastFlush >= FLUSH_INTERVAL_MS)) {

                    for (Order x : batch) {
                        ps.setByte(1, x.segment);
                        ps.setByte(2, x.portId);
                        ps.setLong(3, x.orderId);
                        ps.setString(4, x.symbol);
                        ps.setByte(5, x.side);
                        ps.setInt(6, x.quantity);
                        ps.setDouble(7, x.price);
                        ps.setObject(
                            8,
                            Instant.ofEpochSecond(
                                x.orderTime / 1_000_000_000L,
                                x.orderTime % 1_000_000_000L
                            )
                        );
                        ps.setInt(9, x.memberId);
                        ps.addBatch();
                    }

                    ps.executeBatch();
                    batch.clear();
                    lastFlush = now;
                }
            }
        } catch (Exception e) {
            e.printStackTrace(); // add logger if needed
        }
    }

    @Override
    public void close() throws Exception {
        running = false;
        if (writerThread != null) writerThread.join();

        if (ps != null) ps.close();
        if (conn != null) conn.close();
    }
}
