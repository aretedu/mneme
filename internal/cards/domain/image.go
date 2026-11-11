package domain

import (
	"errors"
	"time"
	"uuid"
)

var (
	ErrImageNotFound = errors.New("image not found")
	ErrImageRejected = errors.New("image rejected")
)

type Image struct {
	ID          uuid.UUID
	CardID      uuid.UUID
	UserID      uuid.UUID
	ObjectKey   string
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

func ImageObjectKey(userID, imageID uuid.UUID) string {
	return "cards/" + userID.String() + "/" + imageID.String()
}

func NewImage(id, cardID, userID uuid.UUID, contentType string, width, height int, size int64, now time.Time) Image {
	return Image{
		ID:          id,
		CardID:      cardID,
		UserID:      userID,
		ObjectKey:   ImageObjectKey(userID, id),
		ContentType: contentType,
		Width:       width,
		Height:      height,
		Size:        size,
		CreatedAt:   now,
	}
}
