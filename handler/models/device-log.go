package models

import "github.com/jinzhu/gorm"

// DeviceLog lưu trữ mỗi tin nhắn MQTT nhận được từ các thiết bị.

// DeviceLog ánh xạ tới bảng 'device_logs' trong database
// Cấu trúc:
//   gorm.Model: nhúng (embed) field ID, CreatedAt, UpdatedAt, DeletedAt
//   DeviceId: ID của thiết bị gửi message
//   DeviceType: loại thiết bị
//   Data: payload thô từ MQTT message (JSON)
type DeviceLog struct {
	gorm.Model

	DeviceId   int    `gorm:"column:DeviceId"`
	DeviceType int    `gorm:"column:DeviceType"`
	Data       string `gorm:"column:Data"`
}
