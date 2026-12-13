package processor_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/cards/adapter/out/processor"
	"github.com/aretedu/mneme/internal/cards/cards/domain"
	"github.com/aretedu/mneme/kit/images"
)

func TestProcessorMapsRejectionsToDomain(t *testing.T) {
	p := processor.NewProcessor(images.DefaultLimits())

	_, err := p.Normalize(strings.NewReader("<svg onload=alert(1)>"))

	require.ErrorIs(t, err, domain.ErrImageRejected)
	require.EqualError(t, err, images.ErrUnsupported.Error())
}

func TestProcessorNormalizes(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i := range src.Pix {
		src.Pix[i] = 0xff
	}

	src.Set(0, 0, color.NRGBA{R: 255, A: 255})

	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, src))

	pic, err := processor.NewProcessor(images.DefaultLimits()).Normalize(&buf)

	require.NoError(t, err)
	require.Equal(t, "image/jpeg", pic.ContentType)
	require.Equal(t, 3, pic.Width)
	require.Equal(t, 2, pic.Height)
}
