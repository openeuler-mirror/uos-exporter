package utils

import (
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/sirupsen/logrus"
)

func HandleSignals(function func()) {
	var callback sync.Once
}
