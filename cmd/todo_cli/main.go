package main

import (
	"flag"
	"fmt"
	"task_manager/internal/filehandler"
	"task_manager/internal/task"
	"task_manager/internal/repository"
	"task_manager/internal/services"

)

func main() {
	fileName := flag.String("f", "task.json", "Name of file to add task to.")
	new := flag.Bool("n", false, "Create a new file.")
	add := flag.Bool("a", false, "Add new Task to file.")
	title := flag.String("t", "", "Title of task.")
	deadline := flag.String("dl", "", "Deadline duration. Valid units: m (minutes), h (hours), d (days). \nExample: '45m' or '2d'")
	list := flag.Bool("list", false, "List all tasks")
	delete := flag.String("d", "", "Id of task to delete")

	flag.Parse()


	fileRepo := repository.NewFileRepo(*fileName)
	s := services.NewCliService(fileRepo)

	switch {
	case *new == true:
		filehandler.CreateTaskFile(*fileName)
		fmt.Println("new file created : ", *fileName)
	case *add == true:
		newTask := task.CreateNewTask(*title, *deadline)
		fileRepo.Create(newTask)
	case *list == true:
		fileRepo.List()
	case len(*delete) > 0:
		task.DeleteTask(*fileName, *delete)
	}

}
