package com.bse.rt.metrics;

import com.codahale.metrics.ExponentiallyDecayingReservoir;
import com.codahale.metrics.Histogram;
import org.apache.flink.dropwizard.metrics.DropwizardHistogramWrapper;

public final class LatencyMetric {

    private static final int RESERVOIR_SIZE = 1024;
    private static final double ALPHA = 0.015;

    private LatencyMetric() {}

    public static org.apache.flink.metrics.Histogram create() {
        Histogram dropwizard =
                new Histogram(new ExponentiallyDecayingReservoir(
                        RESERVOIR_SIZE,
                        ALPHA
                ));

        return new DropwizardHistogramWrapper(dropwizard);
    }
}
