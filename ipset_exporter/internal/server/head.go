package server

import (
	"fmt"
	"net/http"
)

type favicon struct {
	body []byte
}

func NewFavicon() *favicon {
}
