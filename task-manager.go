package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Task represents a single task
type Task struct {
	ID          int
	Title       string
	Description string
	Completed   bool
	CreatedAt   time.Time
}

// TaskManager manages a collection of tasks
type TaskManager struct {
	tasks  []Task
	nextID int
}

// NewTaskManager creates a new task manager
func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks:  make([]Task, 0),
		nextID: 1,
	}
}

// AddTask adds a new task
func (tm *TaskManager) AddTask(title, description string) {
	task := Task{
		ID:          tm.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
	}
	tm.tasks = append(tm.tasks, task)
	tm.nextID++
	fmt.Printf("✅ Task '%s' added successfully!\n", title)
}

// ListTasks displays all tasks
func (tm *TaskManager) ListTasks() {
	if len(tm.tasks) == 0 {
		fmt.Println("📝 No tasks found. Add some tasks to get started!")
		return
	}

	fmt.Println("\n📋 Your Tasks:")
	fmt.Println("==============")

	for _, task := range tm.tasks {
		status := "❌"
		if task.Completed {
			status = "✅"
		}

		fmt.Printf("%s [%d] %s\n", status, task.ID, task.Title)
		if task.Description != "" {
			fmt.Printf("    📄 %s\n", task.Description)
		}
		fmt.Printf("    🕐 Created: %s\n\n", task.CreatedAt.Format("2006-01-02 15:04"))
	}
}

// CompleteTask marks a task as completed
func (tm *TaskManager) CompleteTask(id int) error {
	for i, task := range tm.tasks {
		if task.ID == id {
			tm.tasks[i].Completed = true
			fmt.Printf("🎉 Task '%s' completed!\n", task.Title)
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", id)
}

// DeleteTask removes a task
func (tm *TaskManager) DeleteTask(id int) error {
	for i, task := range tm.tasks {
		if task.ID == id {
			// Remove task from slice
			tm.tasks = append(tm.tasks[:i], tm.tasks[i+1:]...)
			fmt.Printf("🗑️  Task '%s' deleted!\n", task.Title)
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", id)
}

// GetStats returns task statistics
func (tm *TaskManager) GetStats() (total, completed, pending int) {
	total = len(tm.tasks)
	for _, task := range tm.tasks {
		if task.Completed {
			completed++
		} else {
			pending++
		}
	}
	return
}

// Main application logic
func main() {
	tm := NewTaskManager()
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("🚀 Welcome to Go Task Manager!")
	fmt.Println("===============================")

	for {
		showMenu()

		fmt.Print("Choose an option: ")
		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			addTaskFlow(tm, reader)
		case "2":
			tm.ListTasks()
		case "3":
			completeTaskFlow(tm, reader)
		case "4":
			deleteTaskFlow(tm, reader)
		case "5":
			showStats(tm)
		case "6":
			fmt.Println("👋 Thanks for using Go Task Manager!")
			return
		default:
			fmt.Println("❌ Invalid option. Please try again.")
		}

		fmt.Println("\nPress Enter to continue...")
		reader.ReadString('\n')
	}
}

func showMenu() {
	fmt.Println("\n📱 What would you like to do?")
	fmt.Println("1. ➕ Add Task")
	fmt.Println("2. 📋 List Tasks")
	fmt.Println("3. ✅ Complete Task")
	fmt.Println("4. 🗑️  Delete Task")
	fmt.Println("5. 📊 Show Stats")
	fmt.Println("6. 🚪 Exit")
}

func addTaskFlow(tm *TaskManager, reader *bufio.Reader) {
	fmt.Print("Enter task title: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)

	if title == "" {
		fmt.Println("❌ Task title cannot be empty!")
		return
	}

	fmt.Print("Enter task description (optional): ")
	description, _ := reader.ReadString('\n')
	description = strings.TrimSpace(description)

	tm.AddTask(title, description)
}

func completeTaskFlow(tm *TaskManager, reader *bufio.Reader) {
	if len(tm.tasks) == 0 {
		fmt.Println("❌ No tasks available to complete!")
		return
	}

	tm.ListTasks()
	fmt.Print("Enter task ID to complete: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	id, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("❌ Invalid task ID!")
		return
	}

	if err := tm.CompleteTask(id); err != nil {
		fmt.Printf("❌ %v\n", err)
	}
}

func deleteTaskFlow(tm *TaskManager, reader *bufio.Reader) {
	if len(tm.tasks) == 0 {
		fmt.Println("❌ No tasks available to delete!")
		return
	}

	tm.ListTasks()
	fmt.Print("Enter task ID to delete: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	id, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("❌ Invalid task ID!")
		return
	}

	if err := tm.DeleteTask(id); err != nil {
		fmt.Printf("❌ %v\n", err)
	}
}

func showStats(tm *TaskManager) {
	total, completed, pending := tm.GetStats()

	fmt.Println("\n📊 Task Statistics:")
	fmt.Println("==================")
	fmt.Printf("📝 Total Tasks: %d\n", total)
	fmt.Printf("✅ Completed: %d\n", completed)
	fmt.Printf("⏳ Pending: %d\n", pending)

	if total > 0 {
		completionRate := float64(completed) / float64(total) * 100
		fmt.Printf("📈 Completion Rate: %.1f%%\n", completionRate)
	}
}
