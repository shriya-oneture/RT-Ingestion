package com.bse.rt.source;

import org.apache.flink.api.common.serialization.DeserializationSchema;
import org.apache.flink.api.common.typeinfo.TypeInformation;

import java.io.IOException;

public class RawByteDeserializationSchema
        implements DeserializationSchema<byte[]> {

    @Override
    public byte[] deserialize(byte[] message) throws IOException {
        return message; // zero-copy pass-through
    }

    @Override
    public boolean isEndOfStream(byte[] nextElement) {
        return false;
    }

    @Override
    public TypeInformation<byte[]> getProducedType() {
        return TypeInformation.of(byte[].class);
    }
}
