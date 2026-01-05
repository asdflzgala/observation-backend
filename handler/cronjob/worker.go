package cronjob

import (
	"context"
	"encoding/json"
	"log"
	"time"

	pb "observation-be/handler/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"observation-be/cmd/provider/services"
	"observation-be/config"
	models "observation-be/handler/models"
	"observation-be/handler/repositories"
	"observation-be/handler/weather"
)

func RunOnce(ctx context.Context) {
	cfg := config.ServiceCfg
	db := services.InitServer().DB

	deviceRepo := repositories.NewDeviceRepository()
	paramRepo := repositories.NewParameterLogRepository()

	devices, _, err := deviceRepo.ListAll(ctx, db)
	if err != nil {
		log.Println("Failed to list devices:", err)
		return
	}
	if len(devices) == 0 {
		log.Println("No devices configured; skip cronjob")
		return
	}

	// Lấy log mới nhất của từng thiết bị
	var (
		latestLogTime                             time.Time
		temp, humidity, pressure, luxVal, rainNow float64
	)

	for _, device := range devices {
		var lastLog models.DeviceLog
		if err := db.Where("DeviceId = ?", device.DeviceId).Order("created_at desc").First(&lastLog).Error; err != nil {
			log.Printf("No sensor log for device %d: %v", device.DeviceId, err)
			continue
		}

		if lastLog.CreatedAt.After(latestLogTime) {
			latestLogTime = lastLog.CreatedAt
		}

		// Parse JSON
		var dataMap map[string]float64
		if err := json.Unmarshal([]byte(lastLog.Data), &dataMap); err != nil {
			continue
		}
		// temperature aliases
		if v, ok := dataMap["temp"]; ok {
			temp = v
		} else if v, ok := dataMap["temperature"]; ok {
			temp = v
		}
		// humidity aliases
		if v, ok := dataMap["humidity"]; ok {
			humidity = v
		} else if v, ok := dataMap["hum"]; ok {
			humidity = v
		}
		// pressure aliases
		if v, ok := dataMap["pressure"]; ok {
			pressure = v
		} else if v, ok := dataMap["press"]; ok {
			pressure = v
		}
		// lux BH1750 sensor
		if v, ok := dataMap["lux"]; ok {
			luxVal = v
		}
		// rain sensor flag (0 or 1).
		if v, ok := dataMap["rain"]; ok {
			if v > 0.5 {
				rainNow = 1
			}
		} else if v, ok := dataMap["rain_now"]; ok {
			if v > 0.5 {
				rainNow = 1
			}
		} else if v, ok := dataMap["rain_sensor"]; ok {
			if v > 0.5 {
				rainNow = 1
			}
		}
	}

	if latestLogTime.IsZero() {
		log.Println("No sensor logs found for any device; skip cronjob")
		return
	}

	var lastParam models.ParameterLog
	if err := db.Order("created_at desc").First(&lastParam).Error; err == nil {
		if !lastParam.CreatedAt.Before(latestLogTime) {
			log.Println("Skip cronjob: latest sensor logs already processed")
			return
		}
	}

	// Gọi OpenWeather lấy gió, mây
	lat := cfg.Weather.DefaultLat
	lon := cfg.Weather.DefaultLon
	cw, err := weather.GetCurrentWeather(lat, lon)
	if err != nil {
		log.Println("Weather API error:", err)
	}

	wind := 0.0
	clouds := 0.0
	if cw != nil {
		wind = cw.Wind.Speed
		clouds = cw.Clouds.All
	}

	// Build features vector
	// [temp, humidity, pressure, cloud, lux, wind]
	features := []float64{temp, humidity, pressure, clouds, luxVal, wind}

	// Gọi hàm ML gRPC một lần với features
	allForecasts := make(map[string]float64)
	if cfg.ML.GRPCAddr != "" {
		// Sử dụng DialContext với thời gian chờ ngắn
		dialCtx, dialCancel := context.WithTimeout(ctx, 5*time.Second)
		defer dialCancel()
		conn, err := grpc.DialContext(dialCtx, cfg.ML.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
		if err != nil {
			log.Println("Failed to connect to ML gRPC server:", err)
		} else {
			defer conn.Close()
			client := pb.NewMLServiceClient(conn)
			modelsToCall := []string{"rain", "extreme_temp", "fog", "thunder"}
			for _, mv := range modelsToCall {
				fv := &pb.FeatureVector{Values: features}
				req := &pb.PredictRequest{Inputs: []*pb.FeatureVector{fv}, ModelVersion: mv}
				ctx2, cancel := context.WithTimeout(ctx, 5*time.Second)
				resp, err := client.Predict(ctx2, req)
				cancel()
				if err != nil {
					log.Printf("ML Predict error for model %s: %v", mv, err)
					continue
				}
				if len(resp.Predictions) > 0 {
					allForecasts[mv] = resp.Predictions[0]
				}
			}
		}
	}

	rainProb := allForecasts["rain"]
	extremeProb := allForecasts["extreme_temp"]
	fogProb := allForecasts["fog"]
	thunderProb := allForecasts["thunder"]
	log.Printf("ML forecasts - inputs: temp=%.2f°C hum=%.1f%% pres=%.1f lux=%.1f wind=%.1f cloud=%.1f rain_now=%.0f | probs: rain=%.3f extreme_temp=%.3f fog=%.3f thunder=%.3f",
		temp, humidity, pressure, luxVal, wind, clouds, rainNow,
		rainProb, extremeProb, fogProb, thunderProb,
	)
	pl := &models.ParameterLog{
		Temperature:     temp,
		Humidity:        humidity,
		Pressure:        pressure,
		Lux:             luxVal,
		WindSpeed:       wind,
		Cloudiness:      clouds,
		RainNow:         rainNow,
		RainProb:        rainProb,
		ExtremeTempProb: extremeProb,
		FogProb:         fogProb,
		ThunderProb:     thunderProb,
	}

	if err := paramRepo.Create(ctx, db, pl); err != nil {
		log.Println("Failed to save parameter log:", err)
	}
}
