package main

import (
	"fmt"
	"time"
)

func LogInfo(m string) {
	curTime := time.Now().Format("02/01/2006 15:04:05")
	fmt.Printf("%s INFO: %s\n", curTime, m)
}

func LogAlert(m string) {
	curTime := time.Now().Format("02/01/2006 15:04:05")
	fmt.Printf("%s ALERT: %s\n", curTime, m)
}

func LogError(m string) {
	curTime := time.Now().Format("02/01/2006 15:04:05")
	fmt.Printf("%s ERROR: %s\n", curTime, m)
}

func LogCritical(m string) {
	curTime := time.Now().Format("02/01/2006 15:04:05")
	fmt.Printf("%s CRITICAL: %s\n", curTime, m)
}
