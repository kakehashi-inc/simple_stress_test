package logger

import (
	"log"
	"os"
	"sync"
)

type Logger struct {
	filename string
	logger   *log.Logger
	file     *os.File
	mu       sync.Mutex
	enabled  bool
}

func New(filename string, enabled bool) *Logger {
	return &Logger{
		filename: filename,
		enabled:  enabled,
	}
}

func (l *Logger) Printf(format string, v ...interface{}) {
	if !l.enabled {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.logger == nil {
		file, err := os.OpenFile(l.filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("Error creating log file %s: %v\n", l.filename, err)
			return
		}
		l.file = file
		l.logger = log.New(file, "", log.LstdFlags)
	}
	l.logger.Printf(format, v...)
}

func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		l.file.Close()
		l.file = nil
		l.logger = nil
	}
}

type LogHelper struct {
	logger      *Logger
	traceLogger *Logger
}

func NewLogHelper(logger, traceLogger *Logger) *LogHelper {
	return &LogHelper{
		logger:      logger,
		traceLogger: traceLogger,
	}
}

func (h *LogHelper) Printf(format string, v ...interface{}) {
	h.logger.Printf(format, v...)
	h.traceLogger.Printf(format, v...)
}
