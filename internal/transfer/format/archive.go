package format

import (
	"archive/zip"
	"bytes"
	"io"
	"regexp"
	"strings"
)

const (
	deckFile    = "deck.json"
	imagesDir   = "images/"
	flagEncrypt = 0x1
)

var imagePath = regexp.MustCompile(`^images/[A-Za-z0-9_-]{1,64}\.(jpg|jpeg|png|webp)$`)

type Archive struct {
	Document Document
	Images   map[string][]byte
}

func ReadArchive(raw []byte, limits Limits) (Archive, error) {
	if int64(len(raw)) > limits.MaxArchiveBytes {
		return Archive{}, invalid("the archive is larger than %d bytes", limits.MaxArchiveBytes)
	}
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return Archive{}, invalid("the file is not a valid zip archive")
	}
	if len(reader.File) > limits.MaxImagesPerArchive+16 {
		return Archive{}, invalid("the archive has too many files")
	}

	entries := make(map[string]*zip.File, len(reader.File))
	for _, f := range reader.File {
		name := f.Name
		if name != deckFile && !imagePath.MatchString(name) {
			continue
		}
		if _, dup := entries[name]; dup {
			return Archive{}, invalid("the archive contains %s twice", name)
		}
		if f.Flags&flagEncrypt != 0 {
			return Archive{}, invalid("encrypted archives are not supported")
		}
		if f.Method != zip.Store && f.Method != zip.Deflate {
			return Archive{}, invalid("%s uses an unsupported compression method", name)
		}
		entries[name] = f
	}

	deck, ok := entries[deckFile]
	if !ok {
		return Archive{}, invalid("the archive has no %s", deckFile)
	}
	var extracted int64
	deckRaw, err := extract(deck, limits.MaxTextBytes, limits, &extracted)
	if err != nil {
		return Archive{}, err
	}
	doc, err := ParseJSON(deckRaw, limits)
	if err != nil {
		return Archive{}, err
	}

	images := map[string][]byte{}
	for i, card := range doc.Cards {
		ref := strings.TrimSpace(card.Image)
		if ref == "" {
			continue
		}
		if _, done := images[ref]; done {
			continue
		}
		if len(images) >= limits.MaxImagesPerArchive {
			return Archive{}, invalid("the archive has more than %d images", limits.MaxImagesPerArchive)
		}
		f, ok := entries[ref]
		if !ok {
			return Archive{}, invalid("card %d: image %s is not in the archive", i+1, ref)
		}
		data, err := extract(f, limits.MaxImageBytes, limits, &extracted)
		if err != nil {
			return Archive{}, err
		}
		images[ref] = data
	}
	return Archive{Document: doc, Images: images}, nil
}

func extract(f *zip.File, maxBytes int64, limits Limits, extracted *int64) ([]byte, error) {
	if f.CompressedSize64 > 0 && f.UncompressedSize64/f.CompressedSize64 > uint64(limits.MaxCompressionRatio) && f.UncompressedSize64 > 1<<20 {
		return nil, invalid("%s is compressed suspiciously well", f.Name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, invalid("%s cannot be read", f.Name)
	}
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil {
		return nil, invalid("%s is damaged", f.Name)
	}
	if int64(len(data)) > maxBytes {
		return nil, invalid("%s is larger than %d bytes", f.Name, maxBytes)
	}
	*extracted += int64(len(data))
	if *extracted > limits.MaxArchiveExtracted {
		return nil, invalid("the archive unpacks to more than %d bytes", limits.MaxArchiveExtracted)
	}
	return data, nil
}

type ArchiveImage struct {
	Name string
	Open func() (io.ReadCloser, error)
}

func WriteArchive(w io.Writer, doc Document, images []ArchiveImage) error {
	archive := zip.NewWriter(w)
	deck, err := archive.Create(deckFile)
	if err != nil {
		return err
	}
	if err := WriteJSON(deck, doc); err != nil {
		return err
	}
	for _, image := range images {
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: image.Name, Method: zip.Store})
		if err != nil {
			return err
		}
		body, err := image.Open()
		if err != nil {
			return err
		}
		_, err = io.Copy(entry, body)
		_ = body.Close()
		if err != nil {
			return err
		}
	}
	return archive.Close()
}
