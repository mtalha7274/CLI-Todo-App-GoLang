package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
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

	// Get ID (you might want to auto-generate this)
	print("ID: ")
	fmt.Scanln(&todo.ID)

	// Get Title
	print("Title: ")
	fmt.Scanln(&todo.Title)

	// Get Completed status
	print("Completed (true/false): ")
	var completedStr string
	fmt.Scanln(&completedStr)
	todo.Completed = completedStr == "true"

	// Get Due Date
	print("Due Date (YYYY-MM-DD): ")
	var dueDateStr string
	fmt.Scanln(&dueDateStr)
	dueDate, err := time.Parse("2006-01-02", dueDateStr)
	if err != nil {
		fmt.Printf("Invalid date format: %v\n", err)
		return
	}
	todo.DueDate = dueDate

	// Get Priority
	print("Priority (0=Low, 1=Medium, 2=High): ")
	var priorityInt int
	fmt.Scanln(&priorityInt)
	if priorityInt < 0 || priorityInt > 2 {
		fmt.Println("Invalid priority. Using Low priority.")
		priorityInt = 0
	}
	todo.Priority = Priority(priorityInt)

	// Set CreatedAt to current time
	todo.CreatedAt = time.Now()

	// Convert todo to JSON bytes
	todoBytes, err := json.Marshal(todo)
	if err != nil {
		fmt.Printf("Error marshaling todo: %v\n", err)
		return
	}

	// Add newline for readability
	todoBytes = append(todoBytes, '\n')
	data = append(data, todoBytes...)

	os.WriteFile(FilePath, data, 0644)

}
