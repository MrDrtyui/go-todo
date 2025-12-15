package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string `yaml:"env"`
	Server   `yaml:"server"`
	Database `yaml:"database"`
	Jwt      `yaml:"jwt"`
}

type Server struct {
	Name string `yaml:"name"`
	Port string `yaml:"port"`
}

type Database struct {
	Url string `yaml:"url"`
}

type Jwt struct {
	Secret string `yaml:"secret"`
}

func MustLoad() (*Config, error) {
	configPath := "./configs/dev.yaml"

	var cfg Config

	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatal("Fatal to read config", err.Error())
		return nil, err
	}
	return &cfg, nil
}
