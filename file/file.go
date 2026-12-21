// Package file чтение и запись файла
package file

import (
	"log"
	"os"
)

func ReadFile(name string) ([]byte, error) {
	data, err := os.ReadFile("data.txt")
	if err != nil {
		log.Fatal(err)
	}
	return data, nil
}

func WriteFile(content []byte, name string) error {
	err := os.WriteFile("output.txt", content, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}
