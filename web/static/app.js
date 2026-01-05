async function fetchJSON(url) {
  // Luôn bỏ cache để chắc chắn lấy dữ liệu mới nhất
  const res = await fetch(url, { cache: 'no-store' });
  if (!res.ok) {
    throw new Error(`HTTP ${res.status}`);
  }
  return res.json();
}

async function loadOverview() {
  try {
    const data = await fetchJSON('/api/metrics/overview?since=24h');
    document.getElementById('metric-device-total').textContent = data.device_total ?? '-';
    document.getElementById('metric-device-online').textContent = data.device_online ?? '-';
    document.getElementById('metric-device-offline').textContent = data.device_offline ?? '-';
    document.getElementById('metric-param-count').textContent = data.parameter_logs_count ?? '-';
    document.getElementById('metric-rain-high').textContent = data.rain_high_count ?? '-';
    document.getElementById('metric-extreme-high').textContent = data.extreme_temp_high_count ?? '-';
  } catch (err) {
    console.error('Failed to load overview', err);
  }
}

function formatPercent(x) {
  if (typeof x !== 'number') return '-';
  return (x * 100).toFixed(1) + '%';
}

async function loadLatestForecast() {
  const container = document.getElementById('latest-forecast-content');
  try {
    const p = await fetchJSON('/api/parameters/latest');
    const createdAt = p.CreatedAt || p.created_at || '';

    const temperature = p.temperature ?? p.Temperature;
    const humidity = p.humidity ?? p.Humidity;
    const pressure = p.pressure ?? p.Pressure;
    const lux = p.lux ?? p.Lux;
    const windSpeed = p.wind_speed ?? p.WindSpeed;
    const cloudiness = p.cloudiness ?? p.Cloudiness;
    const rainNow = p.rain_now ?? p.RainNow;

    const rainProb = p.rain_prob ?? p.RainProb;
    const extremeProb = p.extreme_temp_prob ?? p.ExtremeTempProb;
    const fogProb = p.fog_prob ?? p.FogProb;
    const thunderProb = p.thunder_prob ?? p.ThunderProb;

    container.innerHTML = `
      <div class="forecast-grid">
        <div>
          <h3>Thông số cảm biến</h3>
          <ul>
            <li>Nhiệt độ: <strong>${temperature}</strong></li>
            <li>Độ ẩm: <strong>${humidity}</strong></li>
            <li>Áp suất: <strong>${pressure}</strong></li>
            <li>Lux: <strong>${lux}</strong></li>
            <li>Tốc độ gió: <strong>${windSpeed}</strong></li>
            <li>Mây: <strong>${cloudiness}</strong></li>
            <li>Rain now: <strong>${rainNow}</strong></li>
          </ul>
        </div>
        <div>
          <h3>Xác suất dự báo</h3>
          <ul>
            <li>Mưa: <strong>${formatPercent(rainProb)}</strong></li>
            <li>Nhiệt độ cực đoan: <strong>${formatPercent(extremeProb)}</strong></li>
            <li>Sương mù: <strong>${formatPercent(fogProb)}</strong></li>
            <li>Giông sét: <strong>${formatPercent(thunderProb)}</strong></li>
          </ul>
          <p class="timestamp">Thời gian bản ghi: ${createdAt}</p>
        </div>
      </div>
    `;
  } catch (err) {
    console.error('Failed to load latest forecast', err);
    container.textContent = 'Chưa có dữ liệu parameter_logs hoặc lỗi khi tải.';
  }
}

async function loadDevices() {
  const tbody = document.getElementById('devices-table-body');
  tbody.innerHTML = '';
  try {
    const data = await fetchJSON('/api/devices');
    const items = data.items || [];
    for (const d of items) {
      const tr = document.createElement('tr');
      tr.classList.add('clickable');
      tr.dataset.deviceId = d.DeviceId;
      tr.dataset.deviceName = d.DeviceName || '';
      tr.innerHTML = `
        <td>${d.DeviceId}</td>
        <td>${d.DeviceName || ''}</td>
        <td>${d.DeviceType}</td>
        <td>${d.TopicSub || ''}</td>
        <td>${d.TopicPub || ''}</td>
      `;
      tbody.appendChild(tr);
    }

    tbody.addEventListener('click', (e) => {
      const row = e.target.closest('tr');
      if (!row || !row.dataset.deviceId) return;
      const id = row.dataset.deviceId;
      const name = row.dataset.deviceName;
      loadDeviceLogs(id, name);
    });
  } catch (err) {
    console.error('Failed to load devices', err);
  }
}

async function loadDeviceLogs(deviceId, deviceName) {
  const titleEl = document.getElementById('device-logs-title');
  const tbody = document.getElementById('device-logs-body');
  titleEl.textContent = `Log gần đây cho thiết bị ID ${deviceId}${deviceName ? ' - ' + deviceName : ''}`;
  tbody.innerHTML = '';

  try {
    const data = await fetchJSON(`/api/devices/${deviceId}/logs?limit=120`);
    const items = data.items || [];
    if (!items.length) {
      tbody.innerHTML = '<tr><td colspan="2" class="muted">Chưa có log nào cho thiết bị này.</td></tr>';
      return;
    }
    const sorted = items.slice().sort((a, b) => {
      const ta = new Date(a.CreatedAt || a.created_at || 0).getTime();
      const tb = new Date(b.CreatedAt || b.created_at || 0).getTime();
      return ta - tb;
    });

    const labels = [];
    const temps = [];

    for (const log of sorted) {
      const created = log.CreatedAt || log.created_at || '';
      const tr = document.createElement('tr');
      tr.innerHTML = `
        <td>${created}</td>
        <td><code>${log.Data}</code></td>
      `;
      tbody.appendChild(tr);

      try {
        const payload = JSON.parse(log.Data || '{}');
        const temp = payload.temp ?? payload.temperature;
        if (typeof temp === 'number') {
          labels.push(new Date(created).toLocaleTimeString());
          temps.push(temp);
        }
      } catch (e) {
        // ignore parse errors for chart
      }
    }

    updateDeviceTempChart(labels, temps);
  } catch (err) {
    console.error('Failed to load device logs', err);
    tbody.innerHTML = '<tr><td colspan="2" class="muted">Lỗi khi tải log thiết bị.</td></tr>';
  }
}

let deviceTempChart;

function updateDeviceTempChart(labels, temps) {
  const ctx = document.getElementById('chart-device-temp').getContext('2d');
  if (!deviceTempChart) {
    deviceTempChart = new Chart(ctx, {
      type: 'line',
      data: {
        labels,
        datasets: [{
          label: 'temperature (device log)',
          data: temps,
          borderColor: '#10b981',
          backgroundColor: 'rgba(16, 185, 129, 0.15)',
          tension: 0.2,
          pointRadius: 0,
        }],
      },
      options: {
        responsive: true,
        plugins: {
          legend: { display: false },
        },
      },
    });
  } else {
    deviceTempChart.data.labels = labels;
    deviceTempChart.data.datasets[0].data = temps;
    deviceTempChart.update();
  }
}

let rainChart;
let tempChart;
let timeLabels = [];
let rainSeries = [];
let tempSeries = [];
let lastPointTime = null;

async function loadTimeseriesAndAlerts() {
  const now = new Date();
  const from = new Date(now.getTime() - 24 * 60 * 60 * 1000);
  const fromIso = from.toISOString();
  const toIso = now.toISOString();

  let data;
  try {
    data = await fetchJSON(`/api/parameters/timeseries?from=${encodeURIComponent(fromIso)}&to=${encodeURIComponent(toIso)}`);
  } catch (err) {
    console.error('Failed to load timeseries', err);
    return;
  }

  const points = data.points || [];
  timeLabels = [];
  rainSeries = [];
  tempSeries = [];
  const alerts = [];
  const rainThreshold = 0.7;
  const extremeThreshold = 0.7;

  for (const p of points) {
    const tStr = p.CreatedAt || p.created_at;
    const t = tStr ? new Date(tStr) : null;
    const label = t ? t.toLocaleTimeString() : '';
    timeLabels.push(label);

    const rain = p.rain_prob ?? p.RainProb ?? 0;
    const temp = p.temperature ?? p.Temperature ?? null;
    tempSeries.push(temp);
    rainSeries.push(rain);

    const extreme = p.extreme_temp_prob ?? p.ExtremeTempProb ?? 0;
    const fog = p.fog_prob ?? p.FogProb ?? 0;
    const thunder = p.thunder_prob ?? p.ThunderProb ?? 0;

    // Chỉ cảnh báo khi mưa hoặc nhiệt độ cực đoan vượt ngưỡng
    if (rain > rainThreshold || extreme > extremeThreshold) {
      alerts.push({
        time: tStr,
        rain,
        extreme,
        fog,
        thunder,
      });
    }
  }

  const rainCtx = document.getElementById('chart-rain').getContext('2d');
  if (!rainChart) {
    rainChart = new Chart(rainCtx, {
      type: 'line',
      data: {
        labels: timeLabels,
        datasets: [{
          label: 'rain_prob',
          data: rainSeries,
          borderColor: '#2563eb',
          backgroundColor: 'rgba(37, 99, 235, 0.1)',
          tension: 0.2,
          pointRadius: 0,
        }],
      },
      options: {
        responsive: true,
        scales: {
          y: {
            suggestedMin: 0,
            suggestedMax: 1,
          },
        },
        plugins: {
          legend: { display: false },
        },
      },
    });
  } else {
    rainChart.data.labels = timeLabels;
    rainChart.data.datasets[0].data = rainSeries;
    rainChart.update();
  }

  const tempCtx = document.getElementById('chart-temp').getContext('2d');
  if (!tempChart) {
    tempChart = new Chart(tempCtx, {
      type: 'line',
      data: {
        labels: timeLabels,
        datasets: [{
          label: 'temperature',
          data: tempSeries,
          borderColor: '#f97316',
          backgroundColor: 'rgba(249, 115, 22, 0.1)',
          tension: 0.2,
          pointRadius: 0,
        }],
      },
      options: {
        responsive: true,
        plugins: {
          legend: { display: false },
        },
      },
    });
  } else {
    tempChart.data.labels = timeLabels;
    tempChart.data.datasets[0].data = tempSeries;
    tempChart.update();
  }

  const alertsList = document.getElementById('alerts-list');
  alertsList.innerHTML = '';
  if (!alerts.length) {
    const li = document.createElement('li');
    li.className = 'muted';
    li.textContent = 'Không có cảnh báo nào trong 24h gần đây.';
    alertsList.appendChild(li);
    return;
  }

  const topAlerts = alerts.slice(-10);
  for (const a of topAlerts) {
    const li = document.createElement('li');
    li.className = 'alert-high';
    li.textContent = `${a.time} | rain=${formatPercent(a.rain)} extreme=${formatPercent(a.extreme)} fog=${formatPercent(a.fog)} thunder=${formatPercent(a.thunder)}`;
    alertsList.appendChild(li);
  }
}

async function tickRealtimeCharts() {
  let p;
  try {
    p = await fetchJSON('/api/parameters/latest');
  } catch (err) {
    console.error('Failed to load latest for realtime charts', err);
    return;
  }

  const tStr = p.CreatedAt || p.created_at;
  if (!tStr || tStr === lastPointTime) {
    return;
  }
  lastPointTime = tStr;

  const t = new Date(tStr);
  const label = t.toLocaleTimeString();
  const rain = p.rain_prob ?? p.RainProb ?? 0;
  const temp = p.temperature ?? p.Temperature ?? null;

  timeLabels.push(label);
  rainSeries.push(rain);
  tempSeries.push(temp);

  const maxPoints = 120; // giới hạn số điểm để đồ thị không quá nặng
  if (timeLabels.length > maxPoints) {
    timeLabels.shift();
    rainSeries.shift();
    tempSeries.shift();
  }

  if (rainChart) {
    rainChart.data.labels = timeLabels;
    rainChart.data.datasets[0].data = rainSeries;
    rainChart.update();
  }

  if (tempChart) {
    tempChart.data.labels = timeLabels;
    tempChart.data.datasets[0].data = tempSeries;
    tempChart.update();
  }
}

window.addEventListener('DOMContentLoaded', async () => {
  loadOverview();
  loadLatestForecast();
  loadDevices();
  await loadTimeseriesAndAlerts();

  // Cập nhật lại overview + alerts mỗi 30 giây (nặng hơn vì có timeseries)
  setInterval(() => {
    loadOverview();
    loadTimeseriesAndAlerts();
  }, 30 * 1000);

  // Cập nhật thẻ "Dự báo mới nhất" thường xuyên hơn (3 giây)
  setInterval(() => {
    loadLatestForecast();
  }, 3 * 1000);

  // Tick realtime cho biểu đồ rain/param mỗi 5 giây
  setInterval(() => {
    tickRealtimeCharts();
  }, 5000);
});
