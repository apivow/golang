package service

import (
	"fmt"
	"project_go/internal/model"
	"project_go/internal/store"
)

func Add(name string) error {
	tasks, err := store.Load()
	if err != nil {
		return err
	}

	maxID := 0 
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	newID := maxID + 1

	var newTask model.Task
	newTask.ID = newID
	newTask.Name = name

	tasks = append(tasks, newTask)
	return store.Save(tasks)
}


func Delete(id int) error {
	tasks, err := store.Load()
	if err != nil {
		return err
	}

	var newTasks []model.Task
	for _, task := range tasks {
		if task.ID != id {
			newTasks = append(newTasks, task)
		}
	}

	if len(tasks) == len(newTasks) {
		fmt.Println("Такого ID нет")
	} else {
		fmt.Println("Успешно")
	}

	return store.Save(newTasks)
}


func Read() ([]model.Task, error) {
	tasks, err := store.Load()
	if err != nil {
		return nil, err
	}

	return tasks, nil
}


func Status(name string) (bool, error){
	tasks, err := store.Load()
	if err != nil {
		return false, err
	}

	for _, task := range tasks {
		if task.Name == name {
			return task.Done, nil
		}
	}

	return false, nil
}


func EditStatus(name string) error {
	tasks, err := store.Load()
	if err != nil {
		return err
	}

	for i := range tasks {
		if tasks[i].Name == name {
			if !tasks[i].Done {
				tasks[i].Done = true
			} else if tasks[i].Done {
				tasks[i].Done = false
			}
		}
	}

	return store.Save(tasks)
}