FROM apache/flink:1.16.3

# Install Python and pip (system Python 3.10)
RUN apt-get update && \
    apt-get install -y \
        python3 \
        python3-pip \
        openjdk-11-jdk-headless && \
    ln -sf /usr/bin/python3 /usr/bin/python && \
    rm -rf /var/lib/apt/lists/*

# Install ONLY external Python dependencies
# DO NOT install apache-flink via pip
RUN pip3 install --no-cache-dir clickhouse-driver
