package repositories

import (
	"context"
	dbModel "observation-be/handler/models"
	"time"

	"github.com/jinzhu/gorm"
)

type ParameterLogRepository interface {
	Create(ctx context.Context, db *gorm.DB, p *dbModel.ParameterLog) error

	// GetLatest trả về bản ghi ParameterLog mới nhất (theo CreatedAt)
	GetLatest(ctx context.Context, db *gorm.DB) (*dbModel.ParameterLog, error)

	// ListInRange trả về danh sách ParameterLog trong khoảng thời gian [from, to]
	// Nếu from/to là zero-value thì có thể bỏ filter tương ứng
	ListInRange(ctx context.Context, db *gorm.DB, from, to time.Time) ([]*dbModel.ParameterLog, error)

	// CountHighProbs đếm số bản ghi có xác suất vượt quá các ngưỡng
	CountHighProbs(ctx context.Context, db *gorm.DB, since time.Time, rainThreshold, extremeThreshold float64) (rainHigh int64, extremeHigh int64, err error)

	// CountSince đếm tổng số bản ghi ParameterLog kể từ một thời điểm
	CountSince(ctx context.Context, db *gorm.DB, since time.Time) (int64, error)
}

type parameterLogRepository struct{}

func NewParameterLogRepository() ParameterLogRepository {
	return &parameterLogRepository{}
}

func (r *parameterLogRepository) Create(ctx context.Context, db *gorm.DB, p *dbModel.ParameterLog) error {
	return db.Create(p).Error
}

func (r *parameterLogRepository) GetLatest(ctx context.Context, db *gorm.DB) (*dbModel.ParameterLog, error) {
	var p dbModel.ParameterLog
	if err := db.Order("created_at DESC").First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *parameterLogRepository) ListInRange(ctx context.Context, db *gorm.DB, from, to time.Time) ([]*dbModel.ParameterLog, error) {
	var res []*dbModel.ParameterLog

	q := db.Order("created_at ASC")
	if !from.IsZero() {
		q = q.Where("created_at >= ?", from)
	}
	if !to.IsZero() {
		q = q.Where("created_at <= ?", to)
	}

	if err := q.Find(&res).Error; err != nil {
		return nil, err
	}
	return res, nil
}

func (r *parameterLogRepository) CountHighProbs(ctx context.Context, db *gorm.DB, since time.Time, rainThreshold, extremeThreshold float64) (rainHigh int64, extremeHigh int64, err error) {
	q := db.Model(&dbModel.ParameterLog{})
	if !since.IsZero() {
		q = q.Where("created_at >= ?", since)
	}

	if err = q.Where("rain_prob > ?", rainThreshold).Count(&rainHigh).Error; err != nil {
		return
	}

	q2 := db.Model(&dbModel.ParameterLog{})
	if !since.IsZero() {
		q2 = q2.Where("created_at >= ?", since)
	}
	if err = q2.Where("extreme_temp_prob > ?", extremeThreshold).Count(&extremeHigh).Error; err != nil {
		return
	}

	return
}

func (r *parameterLogRepository) CountSince(ctx context.Context, db *gorm.DB, since time.Time) (int64, error) {
	var count int64
	q := db.Model(&dbModel.ParameterLog{})
	if !since.IsZero() {
		q = q.Where("created_at >= ?", since)
	}
	if err := q.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
