package worker

import (
	"Assignment2/internal/model"
	"fmt"
	"time"
)

type Worker struct {
	ticker    *time.Ticker
	stopChan  chan struct{}
	statsChan chan model.ServerState
	isRunning bool
}

func NewWorker() *Worker {
	return &Worker{
		ticker:    time.NewTicker(5 * time.Second),
		stopChan:  make(chan struct{}),
		statsChan: make(chan model.ServerState, 1),
		isRunning: false,
	}
}

func (w *Worker) Start() {
	if w.isRunning {
		return
	}

	w.isRunning = true
	go w.run()
}

func (w *Worker) Stop() {
	if !w.isRunning {
		return
	}

	w.stopChan <- struct{}{}
	w.ticker.Stop()
	w.isRunning = false
}

func (w *Worker) UpdateStats(stats model.ServerState) {
	select {
	case w.statsChan <- stats:
	default:
	}
}

func (w *Worker) run() {
	var currentStats model.ServerState

	for {
		select {
		case <-w.ticker.C:
			fmt.Printf("[Worker] Stats - Requests: %d, Keys: %d\n",
				currentStats.Requests, currentStats.Keys)

		case stats := <-w.statsChan:
			currentStats = stats

		case <-w.stopChan:
			fmt.Println("[Worker] Stopping...")
			return
		}
	}
}
