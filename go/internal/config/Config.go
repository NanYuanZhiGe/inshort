package config

import (
	"com.nyzg.inshort/internal/constant"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"sync"
)

type Config struct {
	Application Application `yaml:"application"`
	Gin         Gin         `yaml:"gin"`
	DB          DB          `yaml:"db"`
}

type Application struct {
	Name string `yaml:"name"`
}

type Gin struct {
	Release string `yaml:"release"`
	Port    int    `yaml:"port"`
}

type DB struct {
	MaxConn int `yaml:"maxConn"`
	MaxIdle int `yaml:"maxIdle"`
}

var (
	config     *Config
	configOnce sync.Once
	conf_err   = errors.New("配置文件无法加载")
)

func GetConf() (*Config, error) {
	loadConfig()
	if config == nil {
		return nil, conf_err
	}
	return config, nil
}

func loadConfig() {
	configOnce.Do(func() {
		data, err := os.ReadFile("application.yaml")
		if err != nil {
			fmt.Println("操作系统尝试读取application.yaml出错，请检查文件是否存在")
			fmt.Println(err)
			os.Exit(constant.IO_ERROR)
		}
		config = new(Config)
		err = yaml.Unmarshal(data, config)
		if err != nil {
			fmt.Println("解析application.yaml出错，请检查配置类和配置文件是否一一对应")
			os.Exit(-2)
		}
	})
}
