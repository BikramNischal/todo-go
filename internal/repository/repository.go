package repository

import (
	"task_manager/internal/modals"
)


type CliRepository interface{
	Create(modals.Task) error
	List() error 
	Delete(string) error
}