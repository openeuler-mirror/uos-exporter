package server

import (
	"fmt"
	"net/http"
)

type favicon struct {
	body []byte
}

func NewFavicon() *favicon {
	return &favicon{
		body: faviconBodys,
	}
}

func (f *favicon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/x-icon")
}
