package daemon

import (
	"fmt"
	"strings"

	"github.com/fsnotify/fsnotify"
)

type journalChan chan fsnotify.Event

var (
	exitChan    = make(chan struct{})
	watcherPath string
)

func newJournalChan() (journalChan, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("setting fs watch: %w", err)
	}

	if err := watcher.Add(watcherPath); err != nil {
		return nil, fmt.Errorf("adding path onto watch: %w", err)
	}

	jc := make(journalChan)

	go func(w *fsnotify.Watcher) {
		for {
			select {

			case event, ok := <-watcher.Events:
				if !ok {
					exitChan <- struct{}{}
				}
				if strings.HasSuffix(event.Name, ".txt") {
					jc <- event
				}

			case <-exitChan:
				w.Close()
				return
			}
		}
	}(watcher)

	return jc, nil
}

func (jc journalChan) close() {
	close(jc)
}
