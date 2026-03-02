package repository

import (
	"fmt"
	"os"
	"slices"
	"task_manager/internal/filehandler"
	"task_manager/internal/modals"
	"task_manager/internal/task"
	"text/tabwriter"
)

type FileRepo struct {
	file string
}

func NewFileRepo(file string) *FileRepo {
	return &FileRepo{
		file: file,
	}
}

func (f *FileRepo) Create(t modals.Task) error {
	fileData, err := filehandler.ReadFile(f.file)
	if err != nil {
		return err
	}

	existingTasks, err := task.DecodeFileData(fileData)
	if err != nil {
		return err
	}
	existingTasks = append(existingTasks, t)

	encodedTasks, err := task.EncodeTaskData(existingTasks)
	if err != nil {
		return err
	}

	err = filehandler.WriteFile(f.file, encodedTasks)
	if err != nil {
		return err
	}

	fmt.Printf("added new tast: %s\n", t.Title)
	return nil
}

func (f *FileRepo) List() error {
	fileData, err := filehandler.ReadFile(f.file)
	if err != nil {
		return err
	}

	tasks, err := task.DecodeFileData(fileData)
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 1, 1, 1, ' ', tabwriter.Debug)
	fmt.Fprintln(w, "ID\tTitle\tStatus\tCreatedAt\tDeadline")

	for _, task := range tasks {
		taskText := fmt.Sprintf("%s\t%s\t%s\t%v\t%v",
			task.ID, task.Title,
			task.Status,
			task.CreatedAt.Local().Format("2006-01-02 15:04:05"),
			task.Deadline.Local().Format("2006-01-02 15:04:05"))
		fmt.Fprintln(w, taskText)
	}
	w.Flush()
	return nil
}

func (f *FileRepo) UpdateTask(transform func([]modals.Task) []modals.Task) error {
	fileData, err := filehandler.ReadFile(f.file)
	if err != nil {
		return err
	}

	tasks, err := task.DecodeFileData(fileData)
	if err != nil {
		return err
	}

	updatedTasks := transform(tasks)
	encodedData, err := task.EncodeTaskData(updatedTasks)
	if err != nil {
		return err
	}

	err = filehandler.WriteFile(f.file, encodedData)
	if err != nil {
		return err
	}
	return filehandler.WriteFile(f.file, encodedData)
}

func (f *FileRepo) Delete(id string) error {

	err := f.UpdateTask(func(tasks []modals.Task) []modals.Task {
		return slices.DeleteFunc(tasks, func(t modals.Task) bool {
			return id == t.ID
		})
	})

	if err != nil {
		return err
	}

	fmt.Printf("task deleted successfully: %s\n", id)
	return nil
}
