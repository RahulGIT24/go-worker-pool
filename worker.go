package main

import (
	"fmt"
	"sync"
	"time"
)

type Task interface {
	Process()
}

// Email task
type EmailTask struct{
	Email string
	Subject string
	MessageBody string
}

// Image Processing
type ImageProcessing struct{
	imageURL string
}

func (t *EmailTask) Process() {
	fmt.Printf("Processing Emails %s\n", t.Email)
	time.Sleep(time.Second * 2)
}

func (t *ImageProcessing) Process() {
	fmt.Printf("Processing Image URL %s\n", t.imageURL)
	time.Sleep(time.Second * 2)
}

type WorkerPool struct {
	tasks       []Task
	concurrency int
	wg          sync.WaitGroup
	taskChan    chan Task
}

func (w *WorkerPool) worker(){
	for task := range w.taskChan{
		task.Process()
		w.wg.Done()
	}
}

func (w *WorkerPool) Run(){
	w.taskChan = make(chan Task, len(w.tasks))

	for i:=0; i<w.concurrency; i++{
		go w.worker()
	}

	w.wg.Add(len(w.tasks))
	for _, task := range w.tasks{
		w.taskChan <- task
	}

	close(w.taskChan)

	w.wg.Wait()
}