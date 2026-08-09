package daemon

import (
	"database/sql"
	"fmt"
	"log"
)

type DaemonServer struct {
	dbHandle       *sql.DB
	journalWatcher journalChan
}

func NewServer() (*DaemonServer, error) {
	jc, err := newJournalChan()
	if err != nil {
		return nil, fmt.Errorf("creating daemon: %w", err)
	}

	return &DaemonServer{
		dbHandle:       nil,
		journalWatcher: jc,
	}, nil
}

func (ds *DaemonServer) Run() {
	for out := range ds.journalWatcher {
		log.Printf("change at file %s, type of change = %s", out.Name, out.Op.String())
	}
}

func (ds *DaemonServer) Close() {
	ds.journalWatcher.close()
	exitChan <- struct{}{}
}
