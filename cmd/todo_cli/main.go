package main

import (
	"flag"
	"task_manager/internal/filehandler"
	"task_manager/internal/repository"
	"task_manager/internal/services"
)

func main() {
	fileName := flag.String("f", "task.json", "Name of file to add task to.")
	new := flag.Bool("n", false, "Create a new file.")
	add := flag.Bool("a", false, "Add new Task to file.")
	title := flag.String("t", "", "Title of task.")
	deadline := flag.String("dl", "", "Deadline duration. Valid units: m (minutes), h (hours), d (days). \nExample: '45m' or '2d'")
	list := flag.Bool("ls", false, "List all tasks")
	delete := flag.String("d", "", "Id of task to delete")

	flag.Parse()

	fileRepo := repository.NewFileRepo(*fileName)
	s := services.NewCliService(fileRepo)

	switch {
	case *new == true:
		filehandler.CreateTaskFile(*fileName)
	case *add == true:
		s.AddTask(*title, *deadline)
	case *list == true:
		s.ListTask()
	case len(*delete) > 0:
		s.DeleteTaks(*delete)
	}
}

