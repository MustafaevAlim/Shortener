package config

import "github.com/wb-go/wbf/config"

type ConfigApp struct {
	Server  ServerConfig
	Postgre PostgreConfig
	Redis   RedisConfig
}

type PostgreConfig struct {
	User     string
	Password string
	Host     string
	DBName   string
}

type RedisConfig struct {
	Host       string
	Password   string
	DatabaseID int
}

type ServerConfig struct {
	Port string
}

func NewConfig() (*ConfigApp, error) {
	c := config.New()
	err := c.Load(".env")
	if err != nil {
		return nil, err
	}
	cfg := ConfigApp{
		Server: ServerConfig{
			Port: c.GetString("PORT"),
		},
		Postgre: PostgreConfig{
			User:     c.GetString("POSTGRES_USER"),
			Password: c.GetString("POSTGRES_PASSWORD"),
			Host:     c.GetString("POSTGRES_HOST"),
			DBName:   c.GetString("POSTGRES_DB"),
		},
		Redis: RedisConfig{
			Password:   c.GetString("REDIS_PASSWORD"),
			Host:       c.GetString("REDIS_HOST"),
			DatabaseID: c.GetInt("REDIS_DB_ID"),
		},
	}
	return &cfg, nil
}
