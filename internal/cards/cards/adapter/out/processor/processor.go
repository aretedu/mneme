package processor

import (
	"errors"
	"io"

	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/internal/cards/cards/usecase"
	"github.com/aretedu/mneme/kit/images"
)

type Processor struct {
	limits images.Limits
}

var _ usecase.ImageProcessor = Processor{}

func NewProcessor(limits images.Limits) Processor {
	return Processor{limits: limits}
}

func (p Processor) Normalize(r io.Reader) (usecase.Picture, error) {
	img, err := images.Normalize(r, p.limits)
	switch {
	case errors.Is(err, images.ErrTooLarge), errors.Is(err, images.ErrUnsupported), errors.Is(err, images.ErrInvalid):
		return usecase.Picture{}, &domain.ImageError{Message: err.Error()}
	case err != nil:
		return usecase.Picture{}, err
	}

	return usecase.Picture{Data: img.Data, ContentType: img.ContentType, Width: img.Width, Height: img.Height}, nil
}
