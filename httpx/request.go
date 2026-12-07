package httpx

import (
	"net/http"
	"uuid"
)

func PathUUID(r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil || id == uuid.Nil() {
		return uuid.UUID{}, false
	}

	return id, true
}
