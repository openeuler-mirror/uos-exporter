package server

import (
	"net/http"
	"github.com/sirupsen/logrus"
)

type Request struct {
	Request        *http.Request
}
