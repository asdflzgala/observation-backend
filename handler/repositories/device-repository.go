package repositories

import (
	"context"
	dbModel "observation-be/handler/models"

	"github.com/jinzhu/gorm"
)

type DeviceRepository interface {
	// ListAll lấy tất cả devices từ database
	ListAll(ctx context.Context, db *gorm.DB) ([]*dbModel.Device, int64, error)
}

type deviceRepository struct{}

func NewDeviceRepository() DeviceRepository {
	return &deviceRepository{}
}

// ListAll lấy tất cả devices từ database
func (r *deviceRepository) ListAll(ctx context.Context, db *gorm.DB) ([]*dbModel.Device, int64, error) {
	var (
		// models: slice để lưu tất cả Device records từ bảng 'devices'
		models []*dbModel.Device
		count  int64 // Biến đếm tổng số records
	)

	// db.Find(&models) fetch tất cả rows từ bảng 'devices' và map vào slice
	db.Find(&models).Count(&count)

	return models, count, nil
}
