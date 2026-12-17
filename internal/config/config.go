package config

import (
	"errors"
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env    string     `yaml:"env" env:"ENV"`
	Server HttpServer `yaml:"http-server"`
	DB     DataBase   `yaml:"db"`
	RMQ    RabbitMQ   `yaml:"rabbitmq"`
}

type HttpServer struct {
	Host string `yaml:"host" env:"SERVER_HOST" env-default:"localhost"`
	Port int    `yaml:"port" env:"SERVER_PORT" env-default:"8081"`
}

type DataBase struct {
	User     string `yaml:"user" env:"POSTGRES_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"POSTGRES_PASSWORD"`
	Host     string `yaml:"host" env:"POSTGRES_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"POSTGRES_PORT" env-default:"5432"`
	Name     string `yaml:"db_name" env:"POSTGRES_DB" env-default:"movie-reservation"`
	SslMode  string `yaml:"sslmode" env:"POSTGRES_SSLMODE" env-default:"disable"`
}

type RabbitMQ struct {
	Host     string `yaml:"host" env:"RABBITMQ_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"RABBITMQ_PORT" env-default:"5672"`
	User     string `yaml:"user" env:"RABBITMQ_USER" env-default:"guest"`
	Password string `yaml:"password" env:"RABBITMQ_PASSWORD" env-default:"guest"`
	Exchange string `yaml:"exchange" env:"RABBITMQ_EXCHANGE" env-default:"coupon_events"`
}

func BuildDSN(db DataBase) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		db.User,
		db.Password,
		db.Host,
		db.Port,
		db.Name,
		db.SslMode,
	)
}

func BuildRabbitMQDSN(rmq RabbitMQ) string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/", rmq.User, rmq.Password, rmq.Host, rmq.Port)
}

func MustLoadConfig() *Config {
	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		panic(fmt.Sprintf("failed to read config: %s", err))
	}

	if err := validator(cfg); err != nil {
		panic(fmt.Sprintf("incorrect data config: %s", err))
	}

	return &cfg
}

/*
func fetchConfigPath() string {
	var path string

	flag.StringVar(&path, "config-path", "", "path to config")
	flag.Parse()

	if path == "" {
		path = os.Getenv("CONFIG_PATH")
	}

	return path
}
*/

func validator(cfg Config) error {
	if cfg.Server.Port < 1 {
		return errors.New("server port should be positive")
	}
	if cfg.DB.Port < 1 {
		return errors.New("db port should be positive")
	}
	if cfg.DB.Password == "" {
		return errors.New("db password must not be empty")
	}
	if cfg.RMQ.Exchange == "" {
		return errors.New("rabbitmq exchange name must not be empty")
	}
	if cfg.RMQ.Host == "" {
		return errors.New("rabbitmq host must not be empty")
	}
	return nil
}
