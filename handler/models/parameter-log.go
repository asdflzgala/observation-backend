package models

import "github.com/jinzhu/gorm"

// ParameterLog lưu trữ dữ liệu cảm biến được kết hợp và kết quả dự báo
// Mỗi hàng chứa dữ liệu đọc cảm biến tổng hợp, dữ liệu thời tiết bên ngoài
// wind/clouds và xác suất dự đoán được tạo ra bởi ML models.
type ParameterLog struct {
	gorm.Model
	Temperature float64 `gorm:"column:temperature"`
	Humidity    float64 `gorm:"column:humidity"`
	Pressure    float64 `gorm:"column:pressure"`
	Lux         float64 `gorm:"column:lux"`
	WindSpeed   float64 `gorm:"column:wind_speed"`
	Cloudiness  float64 `gorm:"column:cloudiness"`
	RainNow     float64 `gorm:"column:rain_now"`

	RainProb        float64 `gorm:"column:rain_prob"`
	ExtremeTempProb float64 `gorm:"column:extreme_temp_prob"`
	FogProb         float64 `gorm:"column:fog_prob"`
	ThunderProb     float64 `gorm:"column:thunder_prob"`
}
