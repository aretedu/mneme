package images

import (
	"encoding/binary"
	"image"
)

const (
	markerSOS        = 0xDA
	markerAPP1       = 0xE1
	tagOrientation   = 0x0112
	maxJPEGSegments  = 64
	maxIFDEntries    = 512
	orientationNone  = 1
	orientationLimit = 8
)

func jpegOrientation(raw []byte) int {
	pos := 2
	for range maxJPEGSegments {
		if pos+4 > len(raw) || raw[pos] != 0xFF {
			return orientationNone
		}

		marker := raw[pos+1]
		if marker == markerSOS {
			return orientationNone
		}

		length := int(binary.BigEndian.Uint16(raw[pos+2 : pos+4]))
		if length < 2 || pos+2+length > len(raw) {
			return orientationNone
		}

		segment := raw[pos+4 : pos+2+length]
		if marker == markerAPP1 && len(segment) >= 6 && string(segment[:6]) == "Exif\x00\x00" {
			return exifOrientation(segment[6:])
		}

		pos += 2 + length
	}

	return orientationNone
}

func exifOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return orientationNone
	}

	var order binary.ByteOrder

	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return orientationNone
	}

	if order.Uint16(tiff[2:4]) != 42 {
		return orientationNone
	}

	ifd := int(order.Uint32(tiff[4:8]))
	if ifd < 8 || ifd+2 > len(tiff) {
		return orientationNone
	}

	count := int(order.Uint16(tiff[ifd : ifd+2]))
	if count > maxIFDEntries {
		return orientationNone
	}

	for i := range count {
		entry := ifd + 2 + i*12
		if entry+12 > len(tiff) {
			return orientationNone
		}

		if order.Uint16(tiff[entry:entry+2]) != tagOrientation {
			continue
		}

		value := int(order.Uint16(tiff[entry+8 : entry+10]))
		if value < orientationNone || value > orientationLimit {
			return orientationNone
		}

		return value
	}

	return orientationNone
}

func orient(img image.Image, orientation int) image.Image {
	if orientation <= orientationNone || orientation > orientationLimit {
		return img
	}

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	swap := orientation >= 5

	dw, dh := w, h
	if swap {
		dw, dh = h, w
	}

	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))

	for y := range h {
		for x := range w {
			var dx, dy int

			switch orientation {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}

			dst.Set(dx, dy, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}

	return dst
}
