package services

import (
	"task_manager/internal/repository"
	"task_manager/internal/modals"
	"task_manager/internal/task"
	"fmt"
	"time"	
	"os"
)

type CliService struct {
	repo repository.CliRepository
}

func NewCliService(repo repository.CliRepository) *CliService {
	return &CliService{
		repo: repo,
	}
}


func (s *CliService) AddTask(title, deadline string){	
	if title == "" || deadline == "" {
		fmt.Println("Error: -title and -deadline are required when creating a new task.")
		os.Exit(1)
	}

	newTask := &modals.Task{
		ID:        fmt.Sprintf("%d", time.Now().UnixMicro()),
		Title:     title,
		CreatedAt: time.Now(),
		Deadline:  task.ParseDeadline(deadline),
		Status:    modals.Pending,
	}
	s.repo.Create(*newTask)
}

func (s *CliService) ListTask(){
	s.repo.List()
}
