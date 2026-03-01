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
}

func ReadFile(name string) []byte{
	fileBytes, err := os.ReadFile(name)
	if err != nil {
		fmt.Printf("failed to read file %q: %v\n", name, err)
		os.Exit(1)
	}
	return  fileBytes
}

func WriteFile(name string, encodedData []byte){
	err := os.WriteFile(name, encodedData, 0644)
	if err != nil {
		fmt.Printf("failed to write to file %q: %v\n", name, err)
		os.Exit(1)
	}
}
