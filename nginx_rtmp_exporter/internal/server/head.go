package server

import (
	"net/http"
	"github.com/sirupsen/logrus"
)

type favicon struct {
	body []byte
}

func NewFavicon() *favicon {
}
