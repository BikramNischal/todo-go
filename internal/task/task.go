package task

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"task_manager/internal/filehandler"
	"time"
	"task_manager/internal/modals"
)


func ParseDeadline(deadline string) time.Time {
	deadlineRegx := regexp.MustCompile(`^[1-9]\d*[mhd]$`)
	valid := deadlineRegx.MatchString(deadline)

	if !valid {
		fmt.Printf("invalid deadline format: %q\n", deadline)
	}

	duration := deadline[len(deadline)-1]
	timeFrame := deadline[:len(deadline)-1]

	num, err := strconv.Atoi(timeFrame)

	if err != nil {
		fmt.Printf("invalid deadline: %v\n", err)
	}

	if num <= 0 {
		fmt.Printf("invalid deadline: %q\n", deadline)
	}

	switch duration {
	case 'm':
		return time.Now().Add(time.Duration(num) * time.Minute)
	case 'h':
		return time.Now().Add(time.Duration(num) * time.Hour)
	default:
		return time.Now().Add(time.Duration(num*24) * time.Hour)
	}
}

func CreateNewTask(title string, deadline string) modals.Task {
	if title == "" || deadline == "" {
		fmt.Println("Error: -title and -deadline are required when creating a new task.")
		os.Exit(1)
	}

	task := &modals.Task{
		ID:        fmt.Sprintf("%d", time.Now().UnixMicro()),
		Title:     title,
		CreatedAt: time.Now(),
		Deadline:  ParseDeadline(deadline),
		Status:    modals.Pending,
	}
	return *task
}

func DecodeFileData(data []byte) []modals.Task {
	var tasks []modals.Task
	if len(data) == 0 {
		return tasks
	}

	err := json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Printf("failed to parse file: %v\n", err)
		os.Exit(1)
	}
	return tasks
}

func EncodeTaskData(tasks []modals.Task) []byte {
	encodedData, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		fmt.Printf("failed to endcode data: %v", err)
		os.Exit(1)
	}
	return encodedData
}

func DeleteTask(file, id string) {
	tasks := DecodeFileData(filehandler.ReadFile(file))
	tasks = slices.DeleteFunc(tasks, func(t modals.Task) bool {
		return t.ID == id
	})
	filehandler.WriteFile(file, EncodeTaskData(tasks))
	fmt.Printf("deleted task: %s\n", id)
}
