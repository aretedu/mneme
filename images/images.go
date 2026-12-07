package images

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

const (
	ContentTypeJPEG = "image/jpeg"
	ContentTypePNG  = "image/png"
	ContentTypeWebP = "image/webp"
)

var (
	ErrTooLarge    = errors.New("image is too large")
	ErrUnsupported = errors.New("unsupported image format, use JPEG, PNG or WebP")
	ErrInvalid     = errors.New("image is damaged or not an image")
)

type Limits struct {
	MaxBytes    int64
	MaxPixels   int
	MaxSide     int
	JPEGQuality int
}

func DefaultLimits() Limits {
	return Limits{MaxBytes: 10 << 20, MaxPixels: 40_000_000, MaxSide: 1600, JPEGQuality: 85}
}

type Image struct {
	Data        []byte
	ContentType string
	Width       int
	Height      int
}

type format int

const (
	formatUnknown format = iota
	formatJPEG
	formatPNG
	formatWebP
)

func Normalize(r io.Reader, limits Limits) (Image, error) {
	raw, err := io.ReadAll(io.LimitReader(r, limits.MaxBytes+1))
	if err != nil {
		return Image{}, fmt.Errorf("read image: %w", err)
	}

	if int64(len(raw)) > limits.MaxBytes {
		return Image{}, ErrTooLarge
	}

	kind := sniff(raw)
	if kind == formatUnknown {
		return Image{}, ErrUnsupported
	}

	cfg, err := decodeConfig(kind, raw)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return Image{}, ErrInvalid
	}

	if cfg.Width > limits.MaxPixels/cfg.Height {
		return Image{}, ErrTooLarge
	}

	img, err := decode(kind, raw)
	if err != nil {
		return Image{}, ErrInvalid
	}

	if kind == formatJPEG {
		img = orient(img, jpegOrientation(raw))
	}

	img = fit(img, limits.MaxSide)

	var out bytes.Buffer
	contentType := ContentTypeJPEG

	if opaque(img) {
		err = jpeg.Encode(&out, flatten(img), &jpeg.Options{Quality: limits.JPEGQuality})
	} else {
		contentType = ContentTypePNG
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, img)
	}

	if err != nil {
		return Image{}, fmt.Errorf("encode image: %w", err)
	}

	b := img.Bounds()

	return Image{Data: out.Bytes(), ContentType: contentType, Width: b.Dx(), Height: b.Dy()}, nil
}

func sniff(raw []byte) format {
	switch {
	case len(raw) >= 3 && raw[0] == 0xFF && raw[1] == 0xD8 && raw[2] == 0xFF:
		return formatJPEG
	case len(raw) >= 8 && bytes.Equal(raw[:8], []byte("\x89PNG\r\n\x1a\n")):
		return formatPNG
	case len(raw) >= 12 && bytes.Equal(raw[:4], []byte("RIFF")) && bytes.Equal(raw[8:12], []byte("WEBP")):
		return formatWebP
	}

	return formatUnknown
}

func decodeConfig(kind format, raw []byte) (image.Config, error) {
	switch kind {
	case formatJPEG:
		return jpeg.DecodeConfig(bytes.NewReader(raw))
	case formatPNG:
		return png.DecodeConfig(bytes.NewReader(raw))
	case formatWebP:
		return webp.DecodeConfig(bytes.NewReader(raw))
	case formatUnknown:
	}

	return image.Config{}, ErrUnsupported
}

func decode(kind format, raw []byte) (image.Image, error) {
	switch kind {
	case formatJPEG:
		return jpeg.Decode(bytes.NewReader(raw))
	case formatPNG:
		return png.Decode(bytes.NewReader(raw))
	case formatWebP:
		return webp.Decode(bytes.NewReader(raw))
	case formatUnknown:
	}

	return nil, ErrUnsupported
}

func fit(img image.Image, maxSide int) image.Image {
	b := img.Bounds()

	w, h := b.Dx(), b.Dy()
	if maxSide <= 0 || (w <= maxSide && h <= maxSide) {
		return img
	}

	if w >= h {
		h = max(1, h*maxSide/w)
		w = maxSide
	} else {
		w = max(1, w*maxSide/h)
		h = maxSide
	}

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)

	return dst
}

func opaque(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return o.Opaque()
	}

	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0xffff {
				return false
			}
		}
	}

	return true
}

func flatten(img image.Image) image.Image {
	switch img.(type) {
	case *image.YCbCr, *image.Gray, *image.RGBA:
		return img
	}

	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)

	return dst
}
