package main

import (
	"fmt"
	"os"
)

var (
	Name    = "ipset_exporter"
	Version = "1.0.0"
)

func main() {
	err := Run(Name, Version)
}
