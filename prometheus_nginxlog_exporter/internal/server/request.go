package server

import (
	"net/http"
)

type Request struct {
	Request        *http.Request
}
