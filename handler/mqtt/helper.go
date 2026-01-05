package mqtt

import (
	"context"
	"log"
	"observation-be/cmd/provider/services"
	dbModel "observation-be/handler/models"
	"observation-be/handler/repositories"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type helper struct {
	mqttClient          mqtt.Client
	mapDevice           map[string]*dbModel.Device
	deviceLogRepository repositories.DeviceLogRepository
}

type Helper interface {
	Start()
}

func NewHelper(addr, user, pwd string, topics []string, mapDevice map[string]*dbModel.Device, clientID string) Helper {
	// Tạo MQTT client options
	// ClientOptions chứa các cấu hình kết nối (broker address, credentials, timeouts, etc.)
	connopts := mqtt.NewClientOptions()
	connopts.AddBroker(addr)
	connopts.SetClientID(clientID)

	if user != "" && pwd != "" {
		connopts.SetUsername(user)
		connopts.SetPassword(pwd)
	}

	// Cấu hình keepalive và timeout
	connopts.SetKeepAlive(60 * time.Second)  // Gửi ping mỗi 60 giây để giữ kết nối sống
	connopts.SetPingTimeout(5 * time.Second) // Timeout chờ pong là 5 giây

	// Tạo helper instance
	h := &helper{
		mapDevice:           mapDevice,
		deviceLogRepository: repositories.NewDeviceLogRepository(),
	}

	// Định nghĩa callback xử lý message
	// onMessageReceived là hàm được gọi mỗi khi MQTT nhận được message.
	var onMessageReceived mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {
		// Log nhận được message
		log.Printf("Received message on topic: %s, message: %s\n", msg.Topic(), string(msg.Payload()))

		// Gọi hàm processDevice để xử lý logic
		h.processDevice(msg.Topic(), string(msg.Payload()))
	}

	// Định nghĩa callback OnConnect
	// Callback này được gọi NGAY SAU KHI kết nối thành công tới broker.
	// Nó là nơi để subscribe topics.
	connopts.OnConnect = func(c mqtt.Client) {
		log.Printf("Connected to %s\n", addr)
		// Duyệt qua từng topic và subscribe
		for _, topic := range topics {
			// Subscribe với QoS=0 (At most once delivery)
			// onMessageReceived: callback được gọi khi có message trên topic này
			if token := c.Subscribe(topic, 0, onMessageReceived); token.Wait() && token.Error() != nil {
				log.Fatalf("Failed to subscribe to topic %s: %v", topic, token.Error())
			}
			log.Printf("Subscribed to topic: %s", topic)
		}
	}

	// Định nghĩa callback OnConnectionLost
	// Callback này được gọi nếu kết nối bị mất (network error, broker shutdown, etc.)
	// Paho MQTT library sẽ tự động thử reconnect.
	connopts.OnConnectionLost = func(client mqtt.Client, err error) {
		log.Println("MQTT connection lost:", err)
	}

	// Tạo MQTT client instance
	client := mqtt.NewClient(connopts)
	h.mqttClient = client

	return h
}

// Start bắt đầu kết nối MQTT
// Hàm này gọi c.Connect() để thực hiện kết nối tới broker.
// Khi kết nối thành công, OnConnect callback sẽ được gọi tự động.
func (h *helper) Start() {
	if token := h.mqttClient.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Failed to connect to MQTT broker: %v", token.Error())
	}
}

// processDevice xử lý message từ MQTT

func (h *helper) processDevice(topic string, payload string) {
	// Tìm device từ topic
	device, ok := h.mapDevice[topic]
	if !ok {
		log.Printf("Received message on unknown topic: %s", topic)
		return
	}

	// Log thông tin message
	log.Printf("Processing message for device type: %d, topic: %s\n", device.DeviceType, topic)

	// Tạo DeviceLog record
	deviceLog := &dbModel.DeviceLog{
		DeviceId:   device.DeviceId,
		DeviceType: device.DeviceType,
		Data:       payload,
	}

	//Lưu vào Database
	db := services.InitServer().DB
	err := h.deviceLogRepository.Create(context.Background(), db, deviceLog)
	if err != nil {
		log.Printf("Failed to save device log: %v", err)
	}
}
