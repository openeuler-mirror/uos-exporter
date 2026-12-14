package main

import (
	"fmt"
	"os"
)

var (
	Name    = "nginx_rtmp_exporter"
	Version = "1.0.0"
)

func main() {
	err := Run(Name, Version)
}
