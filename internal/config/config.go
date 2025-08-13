package config

import (
	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog/log"
	"time"
)

type Config struct {
	Port                 string
	KubeConfig           string
	RedisHost            string
	BrowserDomain        string
	BrowserSessionTTL    time.Duration
	BrowserImage         string
	RunnerImage          string
	IceServers           string
	OpenAIAPIKey         string
	ModelName            string
	ClickjitsuServiceUrl string
}

var k = koanf.New(".")

func Load() (*Config, error) {
	k.Load(confmap.Provider(map[string]interface{}{
		"SERVER_PORT":         "8080",
		"BROWSER_SESSION_TTL": 30 * time.Minute,
		"MODEL_NAME":          "o4-mini",
	}, "."), nil)

	k.Load(file.Provider(".env"), dotenv.Parser())

	if err := k.Load(env.Provider(".", env.Opt{}), nil); err != nil {
		return nil, err
	}

	config := &Config{
		Port:                 k.String("SERVER_PORT"),
		KubeConfig:           k.String("KUBECONFIG"),
		RedisHost:            k.String("REDIS_HOST"),
		BrowserDomain:        k.String("BROWSER_DOMAIN"),
		BrowserSessionTTL:    k.Duration("BROWSER_SESSION_TTL"),
		BrowserImage:         k.String("BROWSER_IMAGE"),
		RunnerImage:          k.String("RUNNER_IMAGE"),
		IceServers:           k.String("ICE_SERVERS"),
		OpenAIAPIKey:         k.String("OPENAI_API_KEY"),
		ClickjitsuServiceUrl: k.String("CLICKJITSU_SERVICE_URL"),
		ModelName:            k.String("MODEL_NAME"),
	}

	log.
		Debug().
		Interface("config", config).
		Msg("Loaded configuration")

	return config, nil
}
