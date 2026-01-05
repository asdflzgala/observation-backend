package services

import (
	"fmt"
	"log"
	"observation-be/config"
	"observation-be/handler/models" // Cần để AutoMigrate
	"sync"
	"time"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

type Server struct {
	DB *gorm.DB
}

var (
	serverInstance *Server
	once           sync.Once
)

func InitServer() *Server {
	once.Do(func() {
		db := initDataBase()
		serverInstance = &Server{
			DB: db,
		}
	})
	return serverInstance
}

func initDataBase() *gorm.DB {
	cfg := config.ServiceCfg // Lấy cấu hình từ file (local.json)

	// Xây dựng DSN
	connectionString := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true&loc=Local",
		cfg.Database.User,
		cfg.Database.Pwd,
		cfg.Database.Addr,
		cfg.Database.DB_name)

	// Mở kết nối
	db, err := gorm.Open("mysql", connectionString)
	if err != nil {
		log.Fatalln(" Connect database error:", err)
		return nil
	}

	// Cấu hình Connection Pool
	// Connection pool quản lý các kết nối tái sử dụng.
	// Thay vì tạo kết nối mới mỗi lần query, hãy dùng kết nối từ pool.
	sqlDB := db.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// AutoMigrate (tạo bảng)
	db.AutoMigrate(&models.Device{}, &models.DeviceLog{}, &models.ParameterLog{})
	log.Println(" Database connection successful and tables migrated (Device, DeviceLog, ParameterLog).")

	return db
}
