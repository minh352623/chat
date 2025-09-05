package initialize

import (
	"ecom/global"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func InitMongoDB() {
	// setup pool size, max idle time, max connecting
	client, err := mongo.Connect(options.Client().ApplyURI(global.Config.MongoDB.URI).SetMaxPoolSize(500).SetMaxConnecting(2000))
	if err != nil {
		log.Fatal(err)
	}

	global.MongoDB = client
	fmt.Println("Connected to MongoDB successfully")
}
