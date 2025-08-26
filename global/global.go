package global

import (
	"ecom/pkg/logger"
	"ecom/pkg/rabbitmq"
	"ecom/pkg/security"
	"ecom/pkg/setting"
	"net/http"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	Config          setting.Config
	Logger          *logger.LoggerZap
	Http            *http.Client = &http.Client{}
	Rdb             *redis.Client
	MongoDB         *mongo.Client
	ServerSetting   *setting.ServerSetting
	SecuritySetting *setting.SecuritySetting
	SecurityService *security.SecurityService
	RabbitMQManager *rabbitmq.QueueManager
)
