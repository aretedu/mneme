package images_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/kit/images"
)

func solid(w, h int, c color.Color) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}

	return img
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))

	return buf.Bytes()
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))

	return buf.Bytes()
}

func withExif(jpegBytes []byte, orientation uint16, extra string) []byte {
	tiff := make([]byte, 8+2+12+4)
	copy(tiff, "MM\x00\x2a")
	binary.BigEndian.PutUint32(tiff[4:], 8)
	binary.BigEndian.PutUint16(tiff[8:], 1)
	binary.BigEndian.PutUint16(tiff[10:], 0x0112)
	binary.BigEndian.PutUint16(tiff[12:], 3)
	binary.BigEndian.PutUint32(tiff[14:], 1)
	binary.BigEndian.PutUint16(tiff[18:], orientation)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	payload = append(payload, extra...)
	segment := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(segment[2:], uint16(len(payload)+2))
	segment = append(segment, payload...)
	out := append([]byte{}, jpegBytes[:2]...)
	out = append(out, segment...)

	return append(out, jpegBytes[2:]...)
}

func TestNormalizeJPEGStripsMetadata(t *testing.T) {
	raw := withExif(encodeJPEG(t, solid(40, 20, color.RGBA{200, 10, 10, 255})), 1, "GPS secret location")

	img, err := images.Normalize(bytes.NewReader(raw), images.DefaultLimits())

	require.NoError(t, err)
	require.Equal(t, images.ContentTypeJPEG, img.ContentType)
	require.Equal(t, 40, img.Width)
	require.Equal(t, 20, img.Height)
	require.NotContains(t, string(img.Data), "Exif")
	require.NotContains(t, string(img.Data), "GPS secret")
}

func TestNormalizeAppliesExifOrientation(t *testing.T) {
	for orientation, rotated := range map[uint16]bool{1: false, 3: false, 6: true, 8: true} {
		raw := withExif(encodeJPEG(t, solid(40, 20, color.White)), orientation, "")

		img, err := images.Normalize(bytes.NewReader(raw), images.DefaultLimits())

		require.NoError(t, err)

		if rotated {
			require.Equal(t, [2]int{20, 40}, [2]int{img.Width, img.Height}, orientation)
		} else {
			require.Equal(t, [2]int{40, 20}, [2]int{img.Width, img.Height}, orientation)
		}
	}
}

func TestNormalizePNG(t *testing.T) {
	t.Run("opaque becomes jpeg", func(t *testing.T) {
		img, err := images.Normalize(bytes.NewReader(encodePNG(t, solid(10, 10, color.NRGBA{1, 2, 3, 255}))), images.DefaultLimits())

		require.NoError(t, err)
		require.Equal(t, images.ContentTypeJPEG, img.ContentType)
	})

	t.Run("transparent stays png", func(t *testing.T) {
		img, err := images.Normalize(bytes.NewReader(encodePNG(t, solid(10, 10, color.NRGBA{1, 2, 3, 100}))), images.DefaultLimits())

		require.NoError(t, err)
		require.Equal(t, images.ContentTypePNG, img.ContentType)
		decoded, err := png.Decode(bytes.NewReader(img.Data))
		require.NoError(t, err)
		_, _, _, a := decoded.At(0, 0).RGBA()
		require.Less(t, a, uint32(0xffff))
	})
}

func TestNormalizeWebP(t *testing.T) {
	for _, name := range []string{"lossless.webp", "alpha.webp"} {
		raw, err := os.ReadFile("testdata/" + name)
		require.NoError(t, err)

		img, err := images.Normalize(bytes.NewReader(raw), images.DefaultLimits())

		require.NoError(t, err, name)
		require.Contains(t, []string{images.ContentTypeJPEG, images.ContentTypePNG}, img.ContentType)
		require.Positive(t, img.Width)
	}
}

func TestNormalizeShrinksLargeImages(t *testing.T) {
	raw := encodePNG(t, solid(3000, 1000, color.NRGBA{0, 0, 0, 255}))

	img, err := images.Normalize(bytes.NewReader(raw), images.DefaultLimits())

	require.NoError(t, err)
	require.Equal(t, 1600, img.Width)
	require.Equal(t, 533, img.Height)
}

func TestNormalizeRejects(t *testing.T) {
	var gifBuf bytes.Buffer
	require.NoError(t, gif.Encode(&gifBuf, solid(2, 2, color.White), nil))
	tiny := images.Limits{MaxBytes: 1 << 20, MaxPixels: 100, MaxSide: 1600, JPEGQuality: 85}

	tests := []struct {
		name   string
		raw    []byte
		limits images.Limits
		err    error
	}{
		{"gif", gifBuf.Bytes(), images.DefaultLimits(), images.ErrUnsupported},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), images.DefaultLimits(), images.ErrUnsupported},
		{"html", []byte("<html><body>hi</body></html>"), images.DefaultLimits(), images.ErrUnsupported},
		{"empty", nil, images.DefaultLimits(), images.ErrUnsupported},
		{"truncated jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 16, 'J', 'F'}, images.DefaultLimits(), images.ErrInvalid},
		{"png header only", []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 20)), images.DefaultLimits(), images.ErrInvalid},
		{"too many pixels", encodePNG(t, solid(20, 20, color.White)), tiny, images.ErrTooLarge},
		{"too many bytes", encodePNG(t, solid(20, 20, color.White)), images.Limits{MaxBytes: 10, MaxPixels: 1000, MaxSide: 10, JPEGQuality: 85}, images.ErrTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := images.Normalize(bytes.NewReader(tt.raw), tt.limits)

			require.ErrorIs(t, err, tt.err)
		})
	}
}

func TestNormalizeRejectsDecompressionBombHeader(t *testing.T) {
	raw := encodePNG(t, solid(1, 1, color.White))
	ihdr := raw[16:24]
	binary.BigEndian.PutUint32(ihdr[0:4], 100000)
	binary.BigEndian.PutUint32(ihdr[4:8], 100000)
	crc := crc32IEEE(raw[12:29])
	binary.BigEndian.PutUint32(raw[29:33], crc)

	_, err := images.Normalize(bytes.NewReader(raw), images.DefaultLimits())

	require.ErrorIs(t, err, images.ErrTooLarge)
}

func FuzzNormalize(f *testing.F) {
	f.Add(withExif(encodeJPEG(&testing.T{}, solid(4, 4, color.White)), 6, ""))
	f.Add(encodePNG(&testing.T{}, solid(4, 4, color.NRGBA{0, 0, 0, 10})))
	f.Add([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x08, 'E', 'x', 'i', 'f', 0, 0})
	limits := images.Limits{MaxBytes: 1 << 16, MaxPixels: 1 << 16, MaxSide: 64, JPEGQuality: 80}
	f.Fuzz(func(t *testing.T, raw []byte) {
		img, err := images.Normalize(bytes.NewReader(raw), limits)
		if err != nil {
			return
		}

		if img.Width <= 0 || img.Height <= 0 || img.Width > 64 || img.Height > 64 {
			t.Fatalf("bad size %dx%d", img.Width, img.Height)
		}
	})
}
