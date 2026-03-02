package filehandler

import (
	"fmt"
	"os"
)

func CreateTaskFile(name string) {
	file, err := os.Create(name)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	fmt.Println("new file created : ", name)
}

func ReadFile(name string) ([]byte, error) {
	fileBytes, err := os.ReadFile(name)
	if err != nil {
		newError := fmt.Errorf("failed to read file: %s", name)
		return nil, newError
	}
	return fileBytes, nil
}

func WriteFile(name string, encodedData []byte) error {
	err := os.WriteFile(name, encodedData, 0644)
	if err != nil {
		newError := fmt.Errorf("failed to write to file: %s", name)
		return newError
	}
	return nil
}
