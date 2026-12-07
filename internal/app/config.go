package app

import (
	"errors"

	lessonsconfig "github.com/aretedu/mneme-audio/internal/lessons/config"
	speechconfig "github.com/aretedu/mneme-audio/internal/speech/config"
	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
)

const serviceName = "mneme-audio"

var defaults = map[string]string{
	"MNEME_HTTP_WRITE_TIMEOUT":    "60s",
	"MNEME_HTTP_SHUTDOWN_TIMEOUT": "15s",
	"MNEME_DRIVE_TIMEOUT":         "30s",
	"MNEME_CARDS_TIMEOUT":         "30s",
}

type Config struct {
	service.Base

	GRPC    grpcx.ServerConfig   `envPrefix:"GRPC_"`
	Drive   service.Client       `envPrefix:"DRIVE_"`
	Cards   service.Client       `envPrefix:"CARDS_"`
	Speech  speechconfig.Config  `envPrefix:"SPEECH_"`
	Lessons lessonsconfig.Config `envPrefix:"LESSONS_"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, defaults)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.GRPC.Validate(),
		c.Drive.Validate("drive"),
		c.Cards.Validate("cards"),
		c.Speech.Validate(),
		c.Lessons.Validate(),
	)
}
