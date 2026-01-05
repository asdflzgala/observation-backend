package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"observation-be/config"
)

type CurrentWeather struct {
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Clouds struct {
		All float64 `json:"all"`
	} `json:"clouds"`
}

func GetCurrentWeather(lat, lon float64) (*CurrentWeather, error) {
	cfg := config.ServiceCfg
	apiKey := cfg.OpenWeatherMap.APIKey
	if apiKey == "" || apiKey == "926afbae07cc2b49946eb1513e0ee8fb" {
		return nil, fmt.Errorf("openweathermap API key is not configured")
	}

	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&appid=%s&units=metric", lat, lon, apiKey)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("OpenWeatherMap returned status %d", resp.StatusCode)
	}

	var cw CurrentWeather
	if err := json.NewDecoder(resp.Body).Decode(&cw); err != nil {
		return nil, err
	}
	return &cw, nil
}
