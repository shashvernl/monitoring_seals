package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"go.yaml.in/yaml/v4"
	"os"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	Kafka    KafkaConfig    `yaml:"kafka"`

	SealSightingsServiceSettings  SealSightingsServiceSettings  `yaml:"SealSightingsServiceSettings"`
	SealStatisticsServiceSettings SealStatisticsServiceSettings `yaml:"SealStatisticsServiceSettings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"-"`
	Password string `yaml:"-"`
	SSLMode  string `yaml:"ssl_mode"`
	DBName   string `yaml:"-"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	DB   int    `yaml:"db"`
}

type KafkaConfig struct {
	Host                       string `yaml:"host"`
	Port                       int    `yaml:"port"`
	SealSightingEventTopicName string `yaml:"seal_sighting_event_topic_name"`
	ConsumerGroupID            string `yaml:"consumer_group_id"`
}

type SealSightingsServiceSettings struct {
	GRPCAddr           string `yaml:"grpcAddr"`
	HTTPAddr           string `yaml:"httpAddr"`
	SealStatisticsAddr string `yaml:"sealStatisticsAddr"`
	MinCount           int    `yaml:"minCount"`
}

type SealStatisticsServiceSettings struct {
	HTTPAddr        string `yaml:"httpAddr"`
	GRPCAddr        string `yaml:"grpcAddr"`
	CacheTTLSeconds int    `yaml:"cacheTTLSeconds"`
}

func LoadConfig(filename string) (*Config, error) {
	err := godotenv.Load()
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("ошибка загрузки .env файла: %w", err)

	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла config: %w", err)

	}
	var config Config

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("ошибка десерализации YAML: %w", err)
	}

	config.Database.Username = os.Getenv("POSTGRES_USER")
	config.Database.Password = os.Getenv("POSTGRES_PASSWORD")
	config.Database.DBName = os.Getenv("POSTGRES_DB")

	if config.Database.Username == "" || config.Database.Password == "" || config.Database.DBName == "" {
		return nil, fmt.Errorf("введите данные БД")

	}
	return &config, nil

}
