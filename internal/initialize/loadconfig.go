package initialize

import (
	"ecom/global"
	"fmt"
	"os"

	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/viper"
)

func LoadConfig() {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "development"
	}

	viper := viper.New()
	viper.AddConfigPath("./config/")
	viper.SetConfigName("environment")
	viper.SetConfigType("yaml")

	// read configuration
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("failed to read configuration: %w", err))
	}

	// Substitute environment variables in the YAML file
	// This step ensures that placeholders like ${PORT} are replaced with actual values
	for _, key := range viper.AllKeys() {
		value := viper.GetString(key)
		if value != "" {
			viper.Set(key, os.ExpandEnv(value)) // os.ExpandEnv replaces ${VAR} with the value of VAR
		}
	}

	// configuration with struct
	if err := viper.Unmarshal(&global.Config); err != nil {
		panic(fmt.Errorf("unable to decode configuration: %w", err))
	}
}
