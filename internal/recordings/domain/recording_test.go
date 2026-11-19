package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContentType(t *testing.T) {
	media, ext, err := ContentType("audio/webm;codecs=opus", []byte{0x1a, 0x45, 0xdf, 0xa3, 1})
	require.NoError(t, err)
	require.Equal(t, "audio/webm", media)
	require.Equal(t, "webm", ext)

	media, ext, err = ContentType("Audio/Ogg; codecs=opus", []byte("OggS...."))
	require.NoError(t, err)
	require.Equal(t, "audio/ogg", media)
	require.Equal(t, "ogg", ext)

	_, _, err = ContentType("audio/webm", []byte("OggS"))
	require.ErrorIs(t, err, ErrInvalid)
	_, _, err = ContentType("text/html", []byte("<html>"))
	require.ErrorIs(t, err, ErrInvalid)
	_, _, err = ContentType("", nil)
	require.ErrorIs(t, err, ErrInvalid)
}

func TestValidDuration(t *testing.T) {
	require.NoError(t, ValidDuration(1000))
	require.Error(t, ValidDuration(-1))
	require.Error(t, ValidDuration(MaxDurationMs+1))
}
