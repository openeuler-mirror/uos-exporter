package server

import "net/http"

type favicon struct {
	body []byte
}

func NewFavicon() *favicon {
}
