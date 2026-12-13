package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

const (
	MaxFolderNameRunes = 100
	MaxFolderDepth     = 6
)

var (
	ErrFolderNotFound = errors.New("folder not found")
	ErrFolderNotEmpty = errors.New("the folder is not empty: move or delete its poems and folders first")
)

type Folder struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ParentID  *uuid.UUID
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewFolder(id, userID uuid.UUID, name string, parentID *uuid.UUID, now time.Time) (Folder, error) {
	f := Folder{ID: id, UserID: userID, CreatedAt: now}
	if err := f.Edit(name, parentID, now); err != nil {
		return Folder{}, err
	}

	return f, nil
}

func (f *Folder) Edit(name string, parentID *uuid.UUID, now time.Time) error {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return &ValidationError{Message: "folder name is required"}
	case !utf8.ValidString(name):
		return &ValidationError{Message: "folder name is not valid text"}
	case utf8.RuneCountInString(name) > MaxFolderNameRunes:
		return &ValidationError{Message: "folder name is too long"}
	case parentID != nil && *parentID == f.ID:
		return &ValidationError{Message: "a folder cannot contain itself"}
	}

	f.Name, f.ParentID, f.UpdatedAt = name, parentID, now

	return nil
}

func CheckPlacement(all []Folder, id uuid.UUID, parentID *uuid.UUID) error {
	byID := make(map[uuid.UUID]Folder, len(all))
	children := map[uuid.UUID][]uuid.UUID{}

	for _, f := range all {
		byID[f.ID] = f
		if f.ParentID != nil {
			children[*f.ParentID] = append(children[*f.ParentID], f.ID)
		}
	}

	depth := 1

	for at := parentID; at != nil; {
		parent, ok := byID[*at]
		if !ok {
			return ErrFolderNotFound
		}

		if parent.ID == id {
			return &ValidationError{Message: "a folder cannot move into its own subfolder"}
		}

		depth++
		if depth > MaxFolderDepth+1 {
			return &ValidationError{Message: "folders are nested too deeply"}
		}

		at = parent.ParentID
	}

	if depth+height(children, id, 0)-1 > MaxFolderDepth {
		return &ValidationError{Message: "folders can be nested at most 6 levels deep"}
	}

	return nil
}

func height(children map[uuid.UUID][]uuid.UUID, id uuid.UUID, guard int) int {
	if guard > MaxFolderDepth*4 {
		return guard
	}

	best := 1
	for _, child := range children[id] {
		best = max(best, 1+height(children, child, guard+1))
	}

	return best
}
