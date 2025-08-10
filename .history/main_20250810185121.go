package main

import "time"

type Priority int

const (
	Low Priority = iota
	Medium
	High
)

type Todo struct {
	ID        int
	Title     string
	Completed bool
	CreatedAt time.Time
	DueDate   time.Time
	Priority
}

func main() {
	for {
		println("Welcome to the Todo App CLI")
		println("1. Add a new todo")
		println("2. List all todos")
		println("3. Update a todo")
		println("4. Delete a todo")
		println("5. Exit")
		println("Enter your choice:")
		break
	}
}
