package domain

import (
	"errors"
	"time"
	"uuid"
)

var (
	ErrImageNotFound = errors.New("image not found")
	ErrImageRejected = errors.New("image rejected")
	ErrStorageFull   = errors.New("your library is full: delete files you no longer need to free up space")
)

type Image struct {
	ID          uuid.UUID
	CardID      uuid.UUID
	UserID      uuid.UUID
	FileID      uuid.UUID
	ContentType string
	Width       int
	Height      int
	Size        int64
	CreatedAt   time.Time
}

type ImageError struct {
	Message string
}

func (e *ImageError) Error() string {
	return e.Message
}

func (e *ImageError) Is(target error) bool {
	return target == ErrImageRejected
}

func NewImage(
	id, cardID, userID, fileID uuid.UUID, contentType string, width, height int, size int64, now time.Time,
) Image {
	return Image{
		ID:          id,
		CardID:      cardID,
		UserID:      userID,
		FileID:      fileID,
		ContentType: contentType,
		Width:       width,
		Height:      height,
		Size:        size,
		CreatedAt:   now,
	}
}
