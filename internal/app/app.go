package app

import (
	"github.com/gofiber/fiber/v3"
	"gopkg.in/yaml.v3"
	"os"
)

type Config struct {
	Listeners struct {
		Api        string `yaml:"api"`
		Blockchain string `yaml:"blockchain"`
	} `yaml:"listeners"`
}

func loadConfig(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}

type App struct {
	Config    Config
	ApiServer *fiber.App
}

func New() (*App, error) {
	cfg, err := loadConfig("configs/mav.yaml")
	if err != nil {
		return nil, err
	}

	apiServer := fiber.New()

	return &App{
		Config:    cfg,
		ApiServer: apiServer,
	}, nil
}
