package models

// Device là cấu hình của một thiết bị IoT trong hệ thống.
// Backend sử dụng bảng này để biết phải subscribe topic MQTT nào.

// Device ánh xạ tới bảng 'devices' trong database
// Bảng này lưu thông tin cấu hình cho mỗi thiết bị:
//   DeviceId: định danh duy nhất của thiết bị
//   DeviceType: loại thiết bị (ví dụ: 1 = DHT22 sensor)
//   TopicSub: MQTT topic mà backend lắng nghe tin nhắn từ thiết bị
//   TopicPub: MQTT topic mà backend gửi lệnh tới thiết bị
type Device struct {
	DeviceId   int    `gorm:"column:DeviceId;primaryKey"`
	DeviceType int    `gorm:"column:DeviceType"`
	DeviceName string `gorm:"column:DeviceName"`
	Status     string `gorm:"column:Status"`
	TopicSub   string `gorm:"column:TopicSub"`
	TopicPub   string `gorm:"column:TopicPub"`
	Data       string `gorm:"column:Data"`
}
