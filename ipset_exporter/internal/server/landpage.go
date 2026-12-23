package server

import (
	"fmt"
	"bytes"
	"net/http"
	"text/template"
)

type LandingPageConfig struct {
	CSS     string
	Name    string
	Links   []LandingPageLinks
}
