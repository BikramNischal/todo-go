package repository

import (
	"fmt"
	"task_manager/internal/filehandler"
	"task_manager/internal/modals"
	"task_manager/internal/task"
	"text/tabwriter"
	"os"
)

type FileRepo struct {
	file string
}

func NewFileRepo(file string) *FileRepo {
	return &FileRepo{
		file: file,
	}
}

func (f *FileRepo) Create(t modals.Task) {
	fileData := filehandler.ReadFile(f.file)
	existingTasks := task.DecodeFileData(fileData)
	existingTasks = append(existingTasks, t)

	filehandler.WriteFile(f.file, task.EncodeTaskData(existingTasks))
	fmt.Printf("added new tast: %s\n", t.Title)
}

func (f *FileRepo)List() {
	fileData := filehandler.ReadFile(f.file)
	tasks := task.DecodeFileData(fileData)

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
}