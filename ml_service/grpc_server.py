import os
import sys
import time
import argparse
from concurrent import futures

import joblib
import numpy as np
import grpc

from model_utils import prepare_features

# đảm bảo grpc_tools khả dụng
try:
    from grpc_tools import protoc
except Exception:
    protoc = None

# đảm bảo đường dẫn gói proto
HERE = os.path.dirname(__file__)
PROTO_PKG_DIR = os.path.join(HERE, 'proto')
if PROTO_PKG_DIR not in sys.path:
    sys.path.insert(0, PROTO_PKG_DIR)

try:
    import proto.weather_pb2 as pb2
    import proto.weather_pb2_grpc as pb2_grpc
except Exception:
    if protoc is None:
        raise RuntimeError('grpc_tools.protoc not available; install grpcio-tools')
    # generate python gRPC code from handler/proto/weather.proto
    proto_src = os.path.abspath(os.path.join(HERE, '..', 'handler', 'proto', 'weather.proto'))
    if not os.path.exists(proto_src):
        raise RuntimeError(f'Proto source not found: {proto_src}')
    os.makedirs(PROTO_PKG_DIR, exist_ok=True)
    args = [
        'protoc',
        f'-I{os.path.abspath(os.path.join(HERE, ".."))}',
        f'--python_out={PROTO_PKG_DIR}',
        f'--grpc_python_out={PROTO_PKG_DIR}',
        proto_src,
    ]
    ret = protoc.main(args)
    if ret != 0:
        raise RuntimeError('protoc failed with code ' + str(ret))
    import importlib
    importlib.invalidate_caches()
    import proto.weather_pb2 as pb2
    import proto.weather_pb2_grpc as pb2_grpc


class MLService(pb2_grpc.MLServiceServicer):
    def __init__(self, models_dir='models'):
        self.models = {}
        self.models_dir = models_dir
        self._load_models()

    def _load_models(self):
        for name in ['rain', 'extreme_temp', 'fog', 'thunder']:
            path = os.path.join(self.models_dir, f'{name}.joblib')
            try:
                self.models[name] = joblib.load(path)
                print('Loaded model', name)
            except Exception:
                self.models[name] = None
                print('Model not found or failed to load:', path)

    def _predict_one(self, model, values):
        try:
            arr = np.array(values, dtype=float)
            # ensure 2D
            arr2 = arr.reshape(1, -1)
            proba = model.predict_proba(arr2)[0][1]
            return float(proba)
        except Exception:
            return 0.0

    def Predict(self, request, context):
        # request: PredictRequest { repeated FeatureVector inputs = 1; string model_version = 2; }
        mv = request.model_version
        if mv == '':
            mv = 'rain'
        preds = []
        for fv in request.inputs:
            vals = list(fv.values)
            if not vals:
                preds.append(0.0)
                continue

            payload = {
                "temp": vals[0] if len(vals) > 0 else 0.0,
                "humidity": vals[1] if len(vals) > 1 else 0.0,
                "pressure": vals[2] if len(vals) > 2 else 0.0,
                "cloud": vals[3] if len(vals) > 3 else 0.0,
                "lux": vals[4] if len(vals) > 4 else 0.0,
                "wind": vals[5] if len(vals) > 5 else 0.0,
            }

            feats_by_model = prepare_features(payload)
            feats = feats_by_model.get(mv)
            model = self.models.get(mv)
            if model is not None and feats is not None:
                p = self._predict_one(model, feats)
            else:
                p = 0.0
            preds.append(p)
        return pb2.PredictResponse(predictions=preds)


def serve(host='0.0.0.0', port=50051, models_dir='models'):
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=4))
    servicer = MLService(models_dir=models_dir)
    pb2_grpc.add_MLServiceServicer_to_server(servicer, server)
    addr = f'{host}:{port}'
    server.add_insecure_port(addr)
    server.start()
    print('gRPC ML server listening on', addr)
    try:
        while True:
            time.sleep(60)
    except KeyboardInterrupt:
        print('Stopping server...')
        server.stop(0)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--host', default='0.0.0.0')
    parser.add_argument('--port', default=50051, type=int)
    parser.add_argument('--models', default='models')
    args = parser.parse_args()
    serve(host=args.host, port=args.port, models_dir=args.models)
