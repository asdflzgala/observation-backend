# Giải thích cách tính các dự báo thời tiết

File này mô tả cách hệ thống tính 4 dự báo:

- `rain_prob`  – xác suất có mưa
- `extreme_temp_prob` – xác suất nhiệt độ cực đoan (quá nóng / quá lạnh tuỳ model)
- `fog_prob` – xác suất có sương mù
- `thunder_prob` – xác suất có giông sét

Các phần dưới đây dựa trên code trong:
- `ml_service/model_utils.py`
- `ml_service/app.py`

---

## 1. Dữ liệu đầu vào cho ML service

Cronjob bên Go tổng hợp một snapshot dữ liệu tại một thời điểm, rồi gửi sang ML service (gRPC hoặc HTTP) với các trường:

- `temp`      – nhiệt độ không khí (°C)
- `humidity`  – độ ẩm tương đối của không khí (%)
- `pressure`  – áp suất khí quyển
- `cloud`     – độ che phủ mây (%) lấy từ OpenWeatherMap
- `lux`       – cường độ ánh sáng đo từ cảm biến lux
- `wind`      – tốc độ gió lấy từ OpenWeatherMap

Trong `ml_service/model_utils.py`, các giá trị này được đọc vào biến:

```python
temp = float(payload.get("temp", 0.0))
humidity = float(payload.get("humidity", 0.0))
pressure = float(payload.get("pressure", 0.0))
cloud = float(payload.get("cloud", 0.0))
lux = float(payload.get("lux", 0.0))
wind = float(payload.get("wind", 0.0))
```

Sau đó tính **điểm sương (dew point)** và **độ chênh điểm sương**:

```python
def dew_point(temp_c, rh):
    # Magnus formula
    a = 17.27
    b = 237.7
    alpha = (a * temp_c) / (b + temp_c) + math.log(max(rh, 1e-6) / 100.0)
    dp = (b * alpha) / (a - alpha)
    return dp

dp = dew_point(temp, humidity)
dew_point_depression = temp - dp
```

- `dp` là **nhiệt độ điểm sương** (°C).
- `dew_point_depression = temp - dp` là chênh lệch giữa nhiệt độ hiện tại và điểm sương (thường dùng để đánh giá sương mù).

---

## 2. Vector đặc trưng cho từng model

Cuối hàm `prepare_features`, hệ thống tạo 4 vector đặc trưng khác nhau cho 4 model:

```python
f_rain = np.array([temp, humidity, pressure, cloud], dtype=float)
f_extreme_temp = np.array([temp, humidity, pressure, cloud, lux], dtype=float)
f_fog = np.array([(temp - dp), pressure, wind], dtype=float)  # dew_point_depression, pressure, wind
f_thunder = np.array([lux, wind, humidity], dtype=float)
```

Cụ thể:

### 2.1. Model mưa – `rain`

Đầu vào:
- Nhiệt độ `temp`
- Độ ẩm `humidity`
- Áp suất `pressure`
- Độ che phủ mây `cloud`

Vector đặc trưng:

$$
\text{f_rain} = [\text{temp}, \text{humidity}, \text{pressure}, \text{cloud}]
$$

### 2.2. Model nhiệt độ cực đoan – `extreme_temp`

Đầu vào:
- `temp`, `humidity`, `pressure`, `cloud`, `lux`

Vector đặc trưng:

$$
\text{f_extreme} = [\text{temp}, \text{humidity}, \text{pressure}, \text{cloud}, \text{lux}]
$$

### 2.3. Model sương mù – `fog`

Đầu vào:
- Độ chênh điểm sương `temp - dp`
- Áp suất `pressure`
- Tốc độ gió `wind`

Vector đặc trưng:

$$
\text{f_fog} = [\text{temp} - \text{dp}, \text{pressure}, \text{wind}]
$$

### 2.4. Model giông sét – `thunder`

Đầu vào:
- Cường độ ánh sáng `lux`
- Tốc độ gió `wind`
- Độ ẩm `humidity`

Vector đặc trưng:

$$
\text{f_thunder} = [\text{lux}, \text{wind}, \text{humidity}]
$$

Hàm `prepare_features` trả về một dict:

```python
return {
    "rain": f_rain,
    "extreme_temp": f_extreme_temp,
    "fog": f_fog,
    "thunder": f_thunder,
}
```

---

## 3. Cách tính xác suất từ model (rain_prob, extreme_temp_prob, ...)

Trong HTTP API `/predict` (file `ml_service/app.py`) và gRPC server, logic đều giống nhau:

1. Tải model đã huấn luyện từ file `.joblib`:

```python
models['rain'] = joblib.load('models/rain.joblib')
# ... tương tự cho extreme_temp, fog, thunder
```

2. Khi nhận request `/predict`, gọi `prepare_features` để lấy 4 vector đặc trưng.
3. Với mỗi model, dùng `predict_proba` để lấy xác suất lớp **1** (sự kiện xảy ra):

```python
p = models['rain'].predict_proba([feats['rain']])[0][1]
out['rain_prob'] = float(p)
```

- `predict_proba` trả về mảng 2 phần tử `[P(class=0), P(class=1)]`.
- Lấy phần tử `[0][1]` chính là xác suất **class=1** (ví dụ: có mưa).
- Giá trị này (0.0–1.0) được gán sang:
  - `rain_prob`
  - `extreme_temp_prob`
  - `fog_prob`
  - `thunder_prob`

Cuối cùng, backend Go lưu các giá trị này vào bảng `parameter_logs` trong các cột tương ứng:

- `rain_prob`
- `extreme_temp_prob`
- `fog_prob`
- `thunder_prob`

---

## 4. Tóm tắt ngắn gọn

- Backend gửi 6 thông số: nhiệt độ, độ ẩm, áp suất, mây, ánh sáng, gió.
- ML service tính thêm điểm sương và độ chênh điểm sương.
- Mỗi model (mưa, nhiệt độ cực đoan, sương mù, giông) dùng **tổ hợp đặc trưng khác nhau**.
- Mỗi model là bộ phân loại nhị phân, trả về xác suất xảy ra sự kiện (class=1) qua `predict_proba`.
- Các xác suất đó được lưu vào `parameter_logs` để bạn phân tích sau này.

---

## 5. Sequence diagram luồng dự báo

Sơ đồ dưới đây minh hoạ luồng dữ liệu từ cảm biến → backend Go → ML service → database:

```mermaid
sequenceDiagram
  participant Sensor as Cảm biến (MQTT)
  participant MQTT as MQTT Broker
  participant Go as Go Backend (cronjob)
  participant ML as ML Service (gRPC/HTTP)
  participant DB as MySQL (parameter_logs)

  Sensor->>MQTT: Publish JSON (temp, humidity, pressure, lux, ...)
  MQTT->>Go: Forward message
  Go->>DB: Ghi device_logs

  Note over Go: Mỗi chu kỳ cron (1 phút)<br/>gom snapshot mới nhất từ device_logs

  Go->>Weather: Gọi OpenWeatherMap (wind, cloud)
  Weather-->>Go: Trả về wind, cloud

  Go->>ML: Gửi [temp, humidity, pressure, cloud, lux, wind]
  ML->>ML: prepare_features() + predict_proba()
  ML-->>Go: rain_prob, extreme_temp_prob,<br/>fog_prob, thunder_prob

  Go->>DB: Ghi parameter_logs
  DB-->>Go: Lưu các cột: temperature, humidity,<br/>pressure, lux, wind_speed, cloudiness,<br/>rain_now, rain_prob, extreme_temp_prob,<br/>fog_prob, thunder_prob
```

Sơ đồ này giúp bạn thấy rõ:

- Dữ liệu cảm biến thô được lưu ở `device_logs`.
- Cronjob chỉ lấy **snapshot mới nhất** mỗi chu kỳ để dự báo.
- ML service không truy cập DB trực tiếp, mà chỉ nhận feature vector từ Go và trả kết quả xác suất.
- Kết quả cuối cùng nằm ở `parameter_logs` dùng cho phân tích / hiển thị.
