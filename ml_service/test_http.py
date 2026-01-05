import requests
import json

URL = 'http://localhost:8000/predict'

payload = {
    "temp": 25.0,
    "humidity": 70.0,
    "pressure": 1012.0,
    "cloud": 5.0,
    "lux": 300.0,
    "wind": 4.0
}

resp = requests.post(URL, json=payload)
try:
    print('status:', resp.status_code)
    print(json.dumps(resp.json(), indent=2))
except Exception:
    print('Response text:', resp.text)
