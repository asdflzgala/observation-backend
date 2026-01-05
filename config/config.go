package config

import (
	"encoding/json"
	"log"
	"os"
)

type Cfg struct {
	// Database chứa cấu hình kết nối MySQL
	Database struct {
		Addr    string `json:"addr"`
		User    string `json:"user"`
		Pwd     string `json:"password"`
		DB_name string `json:"db_name"`
	} `json:"database"`

	// MQTT chứa cấu hình kết nối MQTT broker
	MQTT struct {
		Addr string `json:"addr"`
		User string `json:"user"`
		Pwd  string `json:"password"`
	} `json:"mqtt"`

	// OpenWeatherMap API key
	OpenWeatherMap struct {
		APIKey string `json:"apikey"`
	} `json:"openweathermap"`

	// ML service gRPC address (Python ML server)
	ML struct {
		GRPCAddr string `json:"grpc_addr"`
	} `json:"ml"`

	Weather struct {
		DefaultLat float64 `json:"default_lat"`
		DefaultLon float64 `json:"default_lon"`
	} `json:"weather"`
}

var ServiceCfg Cfg

func init() {
	// Mở file config/local.json
	file, err := os.Open("config/local.json")
	if err != nil {
		log.Fatalf("[Config] os.Open err: %v", err)
	}
	defer file.Close()

	// Parse JSON từ file vào struct ServiceCfg
	decoder := json.NewDecoder(file)

	err = decoder.Decode(&ServiceCfg)
	if err != nil {
		log.Fatalf("[Config] decoder.Decode err: %v", err)
	}

	log.Println("[Config] Tải cấu hình thành công.")
}
