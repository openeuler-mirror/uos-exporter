package server

import (
	"bytes"
	"net/http"
	"text/template"
	"github.com/sirupsen/logrus"
)

type LandingPageConfig struct {
	CSS     string
	Name    string
	Links   []LandingPageLinks
	Version string
}

type LandingPageLinks struct {
	Address string
	Text    string
}

type LandingPageHandler struct {
}
