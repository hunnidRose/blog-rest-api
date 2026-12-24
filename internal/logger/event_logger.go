package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type EventLogger struct {
	file    *os.File
	events  chan string
	done    chan struct{}
	mu      sync.Mutex
	stopped bool
}

func NewEventLogger(path string) (*EventLogger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	return &EventLogger{
		file:   file,
		events: make(chan string, 100),
		done:   make(chan struct{}),
	}, nil
}

func (l *EventLogger) Start() {
	go l.worker()
}

func (l *EventLogger) LogEvent(event string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.stopped {
		l.events <- event
	}
}

func (l *EventLogger) Stop() {
	l.mu.Lock()
	if !l.stopped {
		l.stopped = true
		close(l.events)
	}
	l.mu.Unlock()
	<-l.done
}

func (l *EventLogger) worker() {
	defer close(l.done)
	defer func() {
		if err := l.file.Close(); err != nil {
			log.Printf("Ошибка закрытия журнала: %v", err)
		}
	}()

	// События текущей секунды записываем в конце следующей
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	events := l.events
	var pending, ready []string
	for events != nil || len(pending) > 0 || len(ready) > 0 {
		select {
		case event, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			pending = append(pending, event)
		case now := <-ticker.C:
			for _, event := range ready {
				if _, err := fmt.Fprintf(l.file, "[%s] %s\n", now.UTC().Format(time.DateTime), event); err != nil {
					log.Printf("Ошибка записи события: %v", err)
				}
			}
			ready, pending = pending, nil
		}
	}
}
