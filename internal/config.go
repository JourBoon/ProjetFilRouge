package internal

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	BackupServer struct {
		Host       string `yaml:"host"`
		Port       int    `yaml:"port"`
		User       string `yaml:"user"`
		RemotePath string `yaml:"remotePath"`
	} `yaml:"backupServer"`

	Backup struct {
		Directories []string `yaml:"directories"`
		KeepLast    int      `yaml:"keepLast"`
	} `yaml:"backup"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	return &cfg, err
}
