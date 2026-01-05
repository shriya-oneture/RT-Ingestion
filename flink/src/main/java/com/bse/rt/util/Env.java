package com.bse.rt.util;

import org.apache.flink.streaming.api.environment.StreamExecutionEnvironment;

public class Env {

    public static StreamExecutionEnvironment get() {
        StreamExecutionEnvironment env =
                StreamExecutionEnvironment.getExecutionEnvironment();

        env.setParallelism(1); // keep deterministic for now
        env.getConfig().disableGenericTypes();

        return env;
    }
}
