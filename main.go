package main

import "fmt"

func main() {
	tasks := []Task{
		&EmailTask{Email: "rg4005450@gmail.com", Subject: "Mail", MessageBody: "BODY"},
		&ImageProcessing{imageURL: "/images"},
	}

	wp := WorkerPool{
		tasks:       tasks,
		concurrency: 5,
	}

	wp.Run()
	fmt.Println("Task done")
}
