package utils

import (
	"github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func HandleSignals(function func()) {
	var callback sync.Once
	sigc := make(chan os.Signal, 1)
}
