package config

import "os"

type DBConfig struct {
	Host, Port, Name, User, Password, SSLMode string
}

func LoadDBConfig() DBConfig {
	return DBConfig{
		Host: os.Getenv("DB_HOST"),
		Port: os.Getenv("DB_PORT"),
		Name: os.Getenv("DB_NAME"),
		User: os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		SSLMode: os.Getenv("DB_SSLMODE"),
	}
}
