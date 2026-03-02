package task

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"task_manager/internal/modals"
	"time"
)

func ParseDeadline(deadline string) (time.Time, error) {
	deadlineRegx := regexp.MustCompile(`^[1-9]\d*[mhd]$`)
	valid := deadlineRegx.MatchString(deadline)

	if !valid {
		fmt.Printf("invalid deadline format: %q\n", deadline)
	}

	duration := deadline[len(deadline)-1]
	timeFrame := deadline[:len(deadline)-1]

	num, err := strconv.Atoi(timeFrame)

	if err != nil {
		return time.Time{}, fmt.Errorf("invalid deadline: %v", err)
	}

	if num <= 0 {
		return time.Time{}, fmt.Errorf("invalid deadline: %q", deadline)
	}

	switch duration {
	case 'm':
		return time.Now().Add(time.Duration(num) * time.Minute), nil
	case 'h':
		return time.Now().Add(time.Duration(num) * time.Hour), nil
	default:
		return time.Now().Add(time.Duration(num*24) * time.Hour), nil
	}
}

func CreateNewTask(title string, deadline string) (*modals.Task, error) {
	if title == "" || deadline == "" {
		fmt.Println("Error: -title and -deadline are required when creating a new task.")
		os.Exit(1)
	}

	parsedDeadline, err := ParseDeadline(deadline)
	if err != nil {
		return nil, err
	}

	task := &modals.Task{
		ID:        fmt.Sprintf("%d", time.Now().UnixMicro()),
		Title:     title,
		CreatedAt: time.Now(),
		Deadline:  parsedDeadline,
		Status:    modals.Pending,
	}
	return task, nil
}

func DecodeFileData(data []byte) ([]modals.Task, error) {
	var tasks []modals.Task
	if len(data) == 0 {
		return tasks, nil
	}

	err := json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %v\n", err)
	}
	return tasks, nil
}

func EncodeTaskData(tasks []modals.Task) ([]byte, error) {
	encodedData, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return nil, fmt.Errorf("failed to endcode data: %v", err)
	}
	return encodedData, nil
}
