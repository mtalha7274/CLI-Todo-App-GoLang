package main

import (
	"fmt"
	"os"
)

func main() {
	for {
		println("Welcome to the Todo App CLI")
		println("1. Add a new todo")
		println("2. List all todos")
		println("3. Update a todo")
		println("4. Delete a todo")
		println("5. Exit")
		println("Enter your choice:")

		var input int
		choice, err := fmt.Scanln(&input)
		if err != nil {
			println("Invalid choice")
			continue
		}
		processChoice(choice)
	}
}

func processChoice(choice int) {
	switch choice {
	case 1:
		addTodo()
	case 2:
		// listTodos()
	case 3:
		// updateTodo()
	}
}

func addTodo() {

	data, err := os.ReadFile(FilePath)
	if err != nil {
		os.Create(FilePath)
		addTodo()
	}

	var todo Todo

	print("Name: ")
	fmt.Scanln(&todo.Title)

	print("Due Date: ")
	fmt.Scanln(&todo.DueDate)

	print("Priority: ")
	fmt.Scanln(&todo.Priority)

	os.WriteFile(FilePath, []byte(todo), 0644)

}
