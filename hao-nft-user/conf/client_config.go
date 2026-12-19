package conf

import (
	"net/http"
	"os"
	"time"

	"github.com/goccy/go-yaml"
)

type ClientConfig struct {
	SmsClient smsConfig `yaml:"sms"`
}

type smsConfig struct {
	BaseURL   string `yaml:"base_url"`
	AccessKey string `yaml:"access_key"`
	Timeout   int    `yaml:"timeout"`
}

type SmsClient struct {
	Clinet http.Client
	Config smsConfig
}

func LoadSmsClinet() (SmsClient, error) {
	data, err := os.ReadFile("./conf/client.yaml")
	if err != nil {
		return SmsClient{}, err
	}

	var cfg ClientConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return SmsClient{}, err
	}
	return SmsClient{
		Clinet: http.Client{
			Timeout: time.Duration(cfg.SmsClient.Timeout) * time.Millisecond,
		},
		Config: cfg.SmsClient,
	}, nil
}
