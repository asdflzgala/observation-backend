package repositories

import (
	"context"
	dbModel "observation-be/handler/models"

	"github.com/jinzhu/gorm"
)

type DeviceLogRepository interface {
	// Create insert một bản ghi DeviceLog mới vào database
	Create(ctx context.Context, db *gorm.DB, log *dbModel.DeviceLog) error

	// ListByDevice lấy các log mới nhất của một device, sắp xếp theo CreatedAt desc
	ListByDevice(ctx context.Context, db *gorm.DB, deviceID int, limit int) ([]*dbModel.DeviceLog, error)

	// GetLatestByDevice trả về log mới nhất của một device
	GetLatestByDevice(ctx context.Context, db *gorm.DB, deviceID int) (*dbModel.DeviceLog, error)
}

type deviceLogRepository struct{}

func NewDeviceLogRepository() DeviceLogRepository {
	return &deviceLogRepository{}
}

// Create insert một bản ghi DeviceLog vào bảng 'device_logs'
func (r *deviceLogRepository) Create(ctx context.Context, db *gorm.DB, log *dbModel.DeviceLog) error {
	// db.Create(log): insert record mới vào bảng 'device_logs'
	return db.Create(log).Error
}

// ListByDevice query các bản ghi DeviceLog của một device, order theo CreatedAt desc
func (r *deviceLogRepository) ListByDevice(ctx context.Context, db *gorm.DB, deviceID int, limit int) ([]*dbModel.DeviceLog, error) {
	var logs []*dbModel.DeviceLog

	q := db.
		Where("DeviceId = ?", deviceID).
		Order("created_at DESC")

	if limit > 0 {
		q = q.Limit(limit)
	}

	if err := q.Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

// GetLatestByDevice lấy bản ghi DeviceLog mới nhất của một device
func (r *deviceLogRepository) GetLatestByDevice(ctx context.Context, db *gorm.DB, deviceID int) (*dbModel.DeviceLog, error) {
	var log dbModel.DeviceLog

	if err := db.
		Where("DeviceId = ?", deviceID).
		Order("created_at DESC").
		First(&log).Error; err != nil {
		return nil, err
	}

	return &log, nil
}
