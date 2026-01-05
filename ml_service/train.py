import argparse
import os
import joblib
import numpy as np
import pandas as pd
from sklearn.linear_model import LogisticRegression
from sklearn.pipeline import Pipeline
from sklearn.preprocessing import StandardScaler


def make_labels(df):
    if 'RainTomorrow' in df.columns:
        y_rain = (df['RainTomorrow'].fillna('No') == 'Yes').astype(int)
    else:
        y_rain = (df['Rainfall'].fillna(0) > 0).astype(int)

    if 'MaxTemp' in df.columns and 'MinTemp' in df.columns:
        max_mean = df['MaxTemp'].mean()
        max_std = df['MaxTemp'].std()
        min_mean = df['MinTemp'].mean()
        min_std = df['MinTemp'].std()
        y_extreme = ((df['MaxTemp'] > max_mean + 2 * max_std) | (df['MinTemp'] < min_mean - 2 * min_std)).astype(int)
    else:
        if 'Temp3pm' in df.columns:
            tmean = df['Temp3pm'].mean(); tstd = df['Temp3pm'].std()
            y_extreme = ((df['Temp3pm'] > tmean + 2 * tstd) | (df['Temp3pm'] < tmean - 2 * tstd)).astype(int)
        else:
            y_extreme = pd.Series(0, index=df.index)

    def dew_point(temp_c, rh):
        a = 17.27; b = 237.7
        alpha = (a * temp_c) / (b + temp_c) + np.log(np.maximum(rh / 100.0, 1e-6))
        return (b * alpha) / (a - alpha)

    if 'Temp9am' in df.columns and 'Humidity9am' in df.columns:
        dp = dew_point(df['Temp9am'].fillna(0.0), df['Humidity9am'].fillna(0.0))
        ddd = (df['Temp9am'].fillna(0.0) - dp)
        cloud = df['Cloud9am'].fillna(0)
        y_fog = ((ddd < 2.0) & (cloud >= 7)).astype(int)
    else:
        y_fog = pd.Series(0, index=df.index)

    if 'WindGustSpeed' in df.columns and 'Rainfall' in df.columns:
        gust = df['WindGustSpeed'].fillna(0)
        rain = df['Rainfall'].fillna(0)
        y_thunder = ((gust > gust.mean() + gust.std()) & (rain > 0)).astype(int)
    else:
        y_thunder = pd.Series(0, index=df.index)

    return y_rain, y_extreme, y_fog, y_thunder


def select_features(df):
    # rain: Temp3pm, Humidity3pm, Pressure9am, Cloud9am
    X_rain = pd.DataFrame({
        'temp': df.get('Temp3pm', df.get('Temp9am')).astype(float),
        'humidity': df.get('Humidity3pm', df.get('Humidity9am')).astype(float),
        'pressure': df.get('Pressure9am', df.get('Pressure3pm')).astype(float),
        'cloud': df.get('Cloud9am', pd.Series(0, index=df.index)).astype(float),
    }).fillna(0.0)

    # extreme temp: temp, humidity, pressure, cloud, lux (use SolarRadiation if present)
    X_extreme = pd.DataFrame({
        'temp': df.get('Temp3pm', df.get('Temp9am')).astype(float),
        'humidity': df.get('Humidity3pm', df.get('Humidity9am')).astype(float),
        'pressure': df.get('Pressure9am', df.get('Pressure3pm')).astype(float),
        'cloud': df.get('Cloud9am', pd.Series(0, index=df.index)).astype(float),
        'lux': df.get('SolarRadiation', pd.Series(0, index=df.index)).astype(float),
    }).fillna(0.0)

    # fog: dew_point_depression (temp - dew_point), pressure, wind
    temp = df.get('Temp9am', pd.Series(0, index=df.index)).astype(float)
    humidity = df.get('Humidity9am', pd.Series(0, index=df.index)).astype(float)
    pressure = df.get('Pressure9am', pd.Series(0, index=df.index)).astype(float)
    wind = df.get('WindGustSpeed', pd.Series(0, index=df.index)).astype(float)
    a = 17.27; b = 237.7
    alpha = (a * temp) / (b + temp) + np.log(np.maximum(humidity / 100.0, 1e-6))
    dp = (b * alpha) / (a - alpha)
    ddd = temp - dp
    X_fog = pd.DataFrame({'ddd': ddd.fillna(0.0), 'pressure': pressure.fillna(0.0), 'wind': wind.fillna(0.0)})

    # thunder: lux, wind, humidity
    X_thunder = pd.DataFrame({
        'lux': df.get('SolarRadiation', pd.Series(0, index=df.index)).astype(float),
        'wind': df.get('WindGustSpeed', pd.Series(0, index=df.index)).astype(float),
        'humidity': df.get('Humidity3pm', df.get('Humidity9am')).astype(float),
    }).fillna(0.0)

    return X_rain, X_extreme, X_fog, X_thunder


def train_and_save(X, y, out_path, name):
    pipe = Pipeline([
        ('scaler', StandardScaler()),
        ('clf', LogisticRegression(max_iter=1000, class_weight='balanced')),
    ])
    pipe.fit(X, y)
    os.makedirs(out_path, exist_ok=True)
    joblib.dump(pipe, os.path.join(out_path, f'{name}.joblib'))
    print(f'Saved model: {name}')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--data', required=True, help='Path to weather CSV (weatherAUS.csv)')
    parser.add_argument('--out', default='models', help='Output folder for models')
    args = parser.parse_args()

    df = pd.read_csv(args.data)
    print('Loaded', len(df), 'rows')

    y_rain, y_extreme, y_fog, y_thunder = make_labels(df)
    X_rain, X_extreme, X_fog, X_thunder = select_features(df)

    train_and_save(X_rain, y_rain, args.out, 'rain')
    train_and_save(X_extreme, y_extreme, args.out, 'extreme_temp')
    train_and_save(X_fog, y_fog, args.out, 'fog')
    train_and_save(X_thunder, y_thunder, args.out, 'thunder')

if __name__ == '__main__':
    main()
