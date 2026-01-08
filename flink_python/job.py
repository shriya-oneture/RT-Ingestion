from pyflink.datastream import StreamExecutionEnvironment

env = StreamExecutionEnvironment.get_execution_environment()
env.set_parallelism(1)

print("Starting RT Ingestion PyFlink job")

env.execute("RT Ingestion PyFlink Job")
