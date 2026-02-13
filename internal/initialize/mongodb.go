package initialize

import (
	"context"
	"ecom/global"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func InitMongoDB() {
	// 1. Lấy context có timeout để tránh hàm Connect treo vô hạn
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().
		ApplyURI(global.Config.MongoDB.URI).
		// Tối ưu Pool: MaxConnecting nên NHỎ HƠN hoặc BẰNG MaxPoolSize
		SetMaxPoolSize(500).
		SetMaxConnecting(50). // Chỉ cho phép 50 kết nối được tạo đồng thời
		SetMinPoolSize(10).   // Giữ ít nhất 10 kết nối luôn sẵn sàng

		// Các tham số Timeout bắt buộc phải có
		SetConnectTimeout(10 * time.Second).
		SetServerSelectionTimeout(5 * time.Second).
		SetMaxConnIdleTime(5 * time.Minute)

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		log.Fatalf("Khởi tạo MongoDB thất bại: %v", err)
	}

	// 2. Cực kỳ quan trọng: Phải Ping để kiểm tra thực sự có kết nối được không
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("Không thể kết nối đến MongoDB (Ping): %v", err)
	}

	global.MongoDB = client
	fmt.Println("Khởi tạo và kết nối MongoDB thành công!")
}
