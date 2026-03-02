package services

import (
	"log"
	"task_manager/internal/repository"
	"task_manager/internal/task"
)

type CliService struct {
	repo repository.CliRepository
}

func NewCliService(repo repository.CliRepository) *CliService {
	return &CliService{
		repo: repo,
	}
}

func (s *CliService) AddTask(title, deadline string) {
	if title == "" || deadline == "" {
		log.Fatalln("Error: -title and -deadline are required when creating a new task.")
	}

	newTask, err := task.CreateNewTask(title, deadline)
	if err != nil {
		log.Fatalf("failed to create new task: %v", err)
	}

	err = s.repo.Create(*newTask)
	if err != nil {
		log.Fatalf("failed to create new task: %v", err)
	}
}

func (s *CliService) ListTask() {
	err := s.repo.List()

	if err != nil {
		log.Fatalf("failed to list task: %v\n", err)
	}

}

func (s *CliService) DeleteTaks(id string) {
	err := s.repo.Delete(id)

	if err != nil {
		log.Fatalf("failed to delete task: %s\n%v\n",id, err)
	}
	
}
