import math
import numpy as np

def dew_point(temp_c, rh):
    # Magnus formula
    a = 17.27
    b = 237.7
    alpha = (a * temp_c) / (b + temp_c) + math.log(max(rh, 1e-6) / 100.0)
    dp = (b * alpha) / (a - alpha)
    return dp


def prepare_features(payload: dict):
    """
    payload expects keys: temp, humidity, pressure, cloud, lux, wind
    Returns feature vector (numpy array) in the order we'll use for models.
    """
    temp = float(payload.get("temp", 0.0))
    humidity = float(payload.get("humidity", 0.0))
    pressure = float(payload.get("pressure", 0.0))
    cloud = float(payload.get("cloud", 0.0))
    lux = float(payload.get("lux", 0.0))
    wind = float(payload.get("wind", 0.0))

    dp = dew_point(temp, humidity)
    dew_point_depression = temp - dp

    # Feature vectors 
    f_rain = np.array([temp, humidity, pressure, cloud], dtype=float)
    f_extreme_temp = np.array([temp, humidity, pressure, cloud, lux], dtype=float)
    f_fog = np.array([ (temp - dp), pressure, wind ], dtype=float)  # dew_point_depression, pressure, wind
    f_thunder = np.array([lux, wind, humidity], dtype=float)

    return {
        "rain": f_rain,
        "extreme_temp": f_extreme_temp,
        "fog": f_fog,
        "thunder": f_thunder,
    }
