package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort       string `mapstructure:"SERVER_PORT"`
	RabbitMQHost     string `mapstructure:"RABBITMQ_HOST"`
	RabbitMQUser     string `mapstructure:"RABBITMQ_USER"`
	RabbitMQPassword string `mapstructure:"RABBITMQ_PASSWORD"`
	RabbitMQVHost    string `mapstructure:"RABBITMQ_VHOST"`
	NameIdentifier   string `mapstructure:"NAME_IDENTIFIER"`
	JWTSecret        string `mapstructure:"JWT_SECRET"`
	JWTExpiresInMin  int    `mapstructure:"JWT_EXPIRES_IN_MIN"`
}

func LoadConfig(path string) (*Config, error) {
	var cfg Config

	viper.SetConfigType("env")
	viper.AutomaticEnv()

	if path != "" {
		if _, err := os.Stat(path); err == nil {
			viper.SetConfigFile(path)
			if err := viper.ReadInConfig(); err != nil {
				if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
					return nil, fmt.Errorf("erro ao ler configuracoes: %w", err)
				}
			}
		}
	}

	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshal das configs: %w", err)
	}

	return &cfg, nil
}

func (c *Config) GetJWTDuration() time.Duration {
	return time.Duration(c.JWTExpiresInMin) * time.Minute
}

func (c *Config) GetEntryQueue() string {
	return fmt.Sprintf("fila.notificacao.entrada.%s", c.NameIdentifier)
}

func (c *Config) GetStatusQueue() string {
	return fmt.Sprintf("fila.notificacao.status.%s", c.NameIdentifier)
}

func (c *Config) GetRabbitMQDSN() string {
	return fmt.Sprintf("amqp://%s:%s@%s/%s",
		c.RabbitMQUser,
		c.RabbitMQPassword,
		c.RabbitMQHost,
		c.RabbitMQVHost,
	)
}
