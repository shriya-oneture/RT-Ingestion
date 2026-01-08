from pyflink.datastream import StreamExecutionEnvironment
from pyflink.datastream.connectors import FlinkKafkaConsumer
from pyflink.common.serialization import SimpleStringSchema

env = StreamExecutionEnvironment.get_execution_environment()
env.set_parallelism(1)

kafka_props = {
    'bootstrap.servers': 'kafka-kafka-1:9092',
    'group.id': 'pyflink-consumer-v2',
    'auto.offset.reset': 'earliest',

    # IMPORTANT FIXES
    'request.timeout.ms': '300000',
    'session.timeout.ms': '30000',
    'max.poll.interval.ms': '300000'
}

kafka_consumer = FlinkKafkaConsumer(
    topics='bse.deriv.p1',
    deserialization_schema=SimpleStringSchema(),
    properties=kafka_props
)

# THIS LINE IS CRITICAL
kafka_consumer.set_start_from_earliest()

stream = env.add_source(kafka_consumer)

stream.print()

env.execute("Kafka → PyFlink (Stable Consumer)")
