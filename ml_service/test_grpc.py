import grpc
import sys
import os

try:
    from proto import weather_pb2 as pb2
    from proto import weather_pb2_grpc as pb2_grpc
except Exception as e:
    print('Error:', e)
    sys.exit(1)


def run(addr='localhost:50051'):
    channel = grpc.insecure_channel(addr)
    stub = pb2_grpc.MLServiceStub(channel)

    fv = pb2.FeatureVector(values=[25.0, 70.0, 1012.0, 5.0, 300.0])
    req = pb2.PredictRequest(inputs=[fv], model_version='rain')
    resp = stub.Predict(req, timeout=5)
    print('Predictions:', list(resp.predictions))


if __name__ == '__main__':
    addr = os.environ.get('ML_GRPC_ADDR', 'localhost:50051')
    run(addr)
