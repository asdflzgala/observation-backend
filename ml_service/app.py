from fastapi import FastAPI
from pydantic import BaseModel
import joblib
import numpy as np
from model_utils import prepare_features

app = FastAPI(title='ML Service')

class PredictRequest(BaseModel):
    temp: float
    humidity: float
    pressure: float
    cloud: float
    lux: float = 0.0
    wind: float = 0.0

models = {}

@app.on_event('startup')
def load_models():
    try:
        models['rain'] = joblib.load('models/rain.joblib')
    except Exception:
        models['rain'] = None
    try:
        models['extreme_temp'] = joblib.load('models/extreme_temp.joblib')
    except Exception:
        models['extreme_temp'] = None
    try:
        models['fog'] = joblib.load('models/fog.joblib')
    except Exception:
        models['fog'] = None
    try:
        models['thunder'] = joblib.load('models/thunder.joblib')
    except Exception:
        models['thunder'] = None

@app.post('/predict')
def predict(req: PredictRequest):
    payload = req.dict()
    feats = prepare_features(payload)
    out = {}

    if models.get('rain') is not None:
        p = models['rain'].predict_proba([feats['rain']])[0][1]
        out['rain_prob'] = float(p)
    else:
        out['rain_prob'] = None

    if models.get('extreme_temp') is not None:
        p = models['extreme_temp'].predict_proba([feats['extreme_temp']])[0][1]
        out['extreme_temp_prob'] = float(p)
    else:
        out['extreme_temp_prob'] = None

    if models.get('fog') is not None:
        p = models['fog'].predict_proba([feats['fog']])[0][1]
        out['fog_prob'] = float(p)
    else:
        out['fog_prob'] = None

    if models.get('thunder') is not None:
        p = models['thunder'].predict_proba([feats['thunder']])[0][1]
        out['thunder_prob'] = float(p)
    else:
        out['thunder_prob'] = None

    return out

@app.get('/')
def root():
    return {'ok': True, 'models_loaded': {k: (v is not None) for k, v in models.items()}}
