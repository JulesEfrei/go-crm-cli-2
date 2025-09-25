package config

import (
	"errors"
	"log"

	"github.com/JulesEfrei/go-crm-cli/internal/storage"
	"github.com/spf13/viper"
)

type AppConfig struct {
	MemoryType        string `mapstructure:"memoryType"` //"memory" | "json" | "sqlite"
	PersistentStorage struct {
		Path string `mapstructure:"path"`
		Name string `mapstructure:"name"`
	} `mapstructure:"persistentStorage"`
	Store storage.Storer
}

var Config AppConfig

func InitConfig() {
	viper.SetDefault("memoryType", "json")
	viper.SetDefault("persistentStorage.path", "data")
	viper.SetDefault("persistentStorage.name", "data")

	viper.SetConfigName("config")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFoundError) {
			log.Println("Configuration file not found. Use default configuration.")
		}
	} else {
		log.Println("Configuration file loaded successfully.")
	}

	if err := viper.Unmarshal(&Config); err != nil {
		log.Fatalf("Unable to unmarshal configuration: %v", err)
	}

	initMemoryType()

	log.Printf("Configuration loaded : Memory Type=%s, Persistant storage name=%s", Config.MemoryType, Config.PersistentStorage.Name)
}

func initMemoryType() {
	switch Config.MemoryType {
	case "json":
		jsonStore, err := storage.NewJsonStorage(Config.PersistentStorage.Path + "/" + Config.PersistentStorage.Name + ".json")
		if err != nil {
			log.Fatalf("failed to create JSON storage: %v", err)
		}
		Config.Store = jsonStore
	case "memory":
		Config.Store = storage.NewMemoryStore()
	case "sqlite":
		gormStore, err := storage.NewGormStorage(Config.PersistentStorage.Path + "/" + Config.PersistentStorage.Name + ".db")
		if err != nil {
			log.Fatalf("failed to create GORM storage: %v", err)
		}
		Config.Store = gormStore
	default:
		Config.Store = storage.NewMemoryStore()
	}
}
