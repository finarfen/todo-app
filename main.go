package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	storage := NewStorage("todos.json")
	todos, err := storage.Load()
	if err != nil {
		fmt.Println("New list of tasks")
		todos = []Todo{}
	}

	if len(os.Args) < 2 {
		printHelp()
		return
	}

	switch os.Args[1] {
	case "add":
		todos = Add(todos, os.Args[2])
		fmt.Println("The task is added")
	case "list":
		List(todos)
	case "done":
		id, _ := strconv.Atoi(os.Args[2])
		todos = Done(todos, id)
		fmt.Println("Done")
	case "delete":
		id, _ := strconv.Atoi(os.Args[2])
		todos = Delete(todos, id)
		fmt.Println("Deleted")
	default:
		printHelp()
	}
	storage.Save(todos)
}

func printHelp() {
	fmt.Println("Commands:")
	fmt.Println("  add <todo> - Add a new task")
	fmt.Println("  list - Show all tasks")
	fmt.Println("  done <id> - Mark task as completed")
	fmt.Println("  help - Show this help message")
}
