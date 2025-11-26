package config

import (
	"log"
	"os"
	"path/filepath"
	"time"
)

func ensureLogDirExists(logDir string) {
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		os.MkdirAll(logDir, os.ModePerm)
	}
}

var (
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
)

func InitLoggers(logDir string) {
	ensureLogDirExists(logDir)

	today := time.Now().Format("2006-01-02")
	infoLogFile := filepath.Join(logDir, today+"-info.log")
	errorLogFile := filepath.Join(logDir, today+"-error.log")

	infoFile, err := os.OpenFile(infoLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("failed to open info log file: %v", err)
	}

	errorFile, err := os.OpenFile(errorLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("failed to open error log file: %v", err)
	}

	InfoLogger = log.New(infoFile, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	ErrorLogger = log.New(errorFile, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
}
