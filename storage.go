package main

import (
	"encoding/json"
	"os"
)

type Storage struct {
	Path string
}

func NewStorage(path string) *Storage {
	return &Storage{Path: path}
}

func (s *Storage) Save(todos []Todo) error {
	data, err := json.MarshalIndent(todos, "", " ") //сериализация данных из структуры Todo в JSON формат
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0644)
}

func (s *Storage) Load() ([]Todo, error) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		return nil, err
	}
	var todos []Todo
	err = json.Unmarshal(data, &todos) //десериализация данных из JSON в структуру Todo
	return todos, err
}
