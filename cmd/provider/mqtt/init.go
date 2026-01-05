package mqtt

import (
	"context"
	"fmt"
	"log"
	"observation-be/cmd/provider/services"
	"observation-be/config"
	"observation-be/handler/models"
	"observation-be/handler/mqtt"
	"observation-be/handler/repositories"
	"sync"
	"time"
)

type Server struct {
	MqttHelperNew mqtt.Helper
}

var (
	serverInstance *Server
	once           sync.Once
)

func InitServer() *Server {
	once.Do(func() {
		serverInstance = &Server{
			MqttHelperNew: initMQTTNew(),
		}
	})
	return serverInstance
}

func initMQTTNew() mqtt.Helper {
	// Tạo Client ID duy nhất
	mqttClientId := fmt.Sprintf("be-%d", time.Now().Unix())

	// Lấy danh sách devices từ Database
	deviceRepository := repositories.NewDeviceRepository()
	tx := services.InitServer().DB // Lấy kết nối database

	deviceModels, _, err := deviceRepository.ListAll(context.Background(), tx)
	if err != nil {
		log.Println(" List device err:", err)
		// Nếu không lấy được devices, topics sẽ rỗng, MQTT sẽ không subscribe topic nào.
	}

	// Xây dựng danh sách topics và mapping device
	var topics []string
	mapDevice := make(map[string]*models.Device)

	log.Println(" Loading topics from database...")

	// Duyệt qua từng device trong database
	for _, deviceModel := range deviceModels {
		// Bỏ qua devices không có TopicSub
		if deviceModel.TopicSub == "" {
			continue
		}

		// Thêm topic vào danh sách subscribe
		topics = append(topics, deviceModel.TopicSub)

		// Ánh xạ: topic -> device
		mapDevice[deviceModel.TopicSub] = deviceModel

		log.Printf(" - Loading topic: %s for DeviceId: %d", deviceModel.TopicSub, deviceModel.DeviceId)
	}

	// Tạo MQTT Helper và bắt đầu kết nối
	cfg := config.ServiceCfg

	mqttHelper := mqtt.NewHelper(
		cfg.MQTT.Addr,
		cfg.MQTT.User,
		cfg.MQTT.Pwd,
		topics,
		mapDevice,
		mqttClientId,
	)
	mqttHelper.Start()
	return mqttHelper
}
