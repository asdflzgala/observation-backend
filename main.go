package main

import (
	"fmt"
	"log"

	// "observation-be/cmd" // Tạm thời bỏ qua router để tập trung vào MQTT
	servicesMqtt "observation-be/cmd/provider/mqtt" //
	"observation-be/cmd/provider/services"
	"observation-be/handler/api"

	// "observation-be/handler/cron-job" // Tạm thời bỏ qua cron-job

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"observation-be/handler/cronjob"
)

func main() {
	//  Khởi tạo Database
	services.InitServer()
	log.Println("[Main] Database Initialized.")

	// Khởi tạo MQTT Server
	servicesMqtt.InitServer()
	log.Println("[Main] MQTT Service Initialized.")

	// Khởi tạo Logger
	Logger, _ := zap.NewProduction()
	defer Logger.Sync()
	sugar := Logger.Sugar()

	// Khởi tạo HTTP Server (Gin Framework)
	r := gin.Default()

	// Healthcheck đơn giản
	r.GET("/ping", func(c *gin.Context) {
		sugar.Info("Ping request received")
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// Đăng ký các API phục vụ dashboard / UI
	api.RegisterRoutes(r)

	// Serve static dashboard UI
	r.Static("/static", "./web/static")
	r.StaticFile("/", "./web/static/index.html")

	// Khởi động Cronjob Scheduler
	// Bắt đầu worker chạy định kỳ (mặc định 10 phút). Trả về cancel func nếu cần dừng.
	cancelCron := cronjob.StartScheduler()
	defer cancelCron()

	// Chạy HTTP Server
	port := 8081
	log.Printf("[Main] Server run at port %d\n", port)
	err := r.Run(fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
