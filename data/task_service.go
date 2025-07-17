package data

import (
	"errors"
	"Task-Management-REST-API/models"
)

var tasks = []models.Task{}
var nextID = 1

func GetAllTasks() []models.Task {
	return tasks
}

func GetTaskByID(id int) (*models.Task, error) {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i], nil
		}
	}
	return nil, errors.New("task not found")
}

func CreateTask(task models.Task) models.Task {
	task.ID = nextID
	nextID++
	tasks = append(tasks, task)
	return task
}

func UpdateTask(id int, updated models.Task) (*models.Task, error) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Title = updated.Title
			tasks[i].Description = updated.Description
			tasks[i].DueDate = updated.DueDate
			tasks[i].Status = updated.Status
			return &tasks[i], nil
		}
	}
	return nil, errors.New("task not found")
}

func DeleteTask(id int) error {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return nil
		}
	}
	return errors.New("task not found")
}
