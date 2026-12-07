package app

import (
	"errors"

	"github.com/aretedu/mneme-kit/grpcx"
	"github.com/aretedu/mneme-kit/service"
	associationsconfig "github.com/aretedu/mneme-poetry/internal/associations/config"
	learningconfig "github.com/aretedu/mneme-poetry/internal/learning/config"
	poemsconfig "github.com/aretedu/mneme-poetry/internal/poems/config"
	recordingsconfig "github.com/aretedu/mneme-poetry/internal/recordings/config"
	stressconfig "github.com/aretedu/mneme-poetry/internal/stress/config"
)

const serviceName = "mneme-poetry"

var defaults = map[string]string{
	"MNEME_HTTP_READ_TIMEOUT":  "60s",
	"MNEME_HTTP_WRITE_TIMEOUT": "60s",
	"MNEME_DRIVE_TIMEOUT":      "30s",
}

type Config struct {
	service.Base

	GRPC         grpcx.ServerConfig        `envPrefix:"GRPC_"`
	Drive        service.Client            `envPrefix:"DRIVE_"`
	Poems        poemsconfig.Config        `envPrefix:"POEMS_"`
	Stress       stressconfig.Config       `envPrefix:"STRESS_"`
	Learning     learningconfig.Config     `envPrefix:"LEARNING_"`
	Associations associationsconfig.Config `envPrefix:"ASSOCIATIONS_"`
	Recordings   recordingsconfig.Config   `envPrefix:"RECORDINGS_"`
}

func LoadConfig(environment map[string]string) (Config, error) {
	return service.Load[Config](serviceName, environment, defaults)
}

func (c Config) Validate() error {
	return errors.Join(
		c.Base.Validate(),
		c.GRPC.Validate(),
		c.Drive.Validate("drive"),
		c.Poems.Validate(),
		c.Stress.Validate(),
		c.Learning.Validate(),
		c.Associations.Validate(),
		c.Recordings.Validate(),
	)
}
