package main

import "fmt"

type Todo struct {
	ID    int //заглавные буквы значат что они публичные, а маленькие - приватные
	Title string
	Done  bool
}

func Add(todos []Todo, title string) []Todo {
	t := Todo{
		ID:    len(todos) + 1,
		Title: title,
		Done:  false,
	}
	return append(todos, t)
}

func List(todos []Todo) {
	if len(todos) == 0 {
		fmt.Println("List is empty")
		return
	}
	for _, t := range todos {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Printf("%d %s %s\n", t.ID, status, t.Title)
	}
}

func Done(todos []Todo, id int) []Todo {
	for i := range todos {
		if todos[i].ID == id {
			todos[i].Done = true
		}
	}
	return todos
}

func Delete(todos []Todo, id int) []Todo {
	result := []Todo{}
	for _, t := range todos {
		if t.ID != id {
			result = append(result, t)
		}
	}
	return result
}
