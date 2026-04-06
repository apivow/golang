package store

import (
	"encoding/json"
	"os"
	"project_go/internal/model"
)

func Save(newTask []model.Task) error {
	file, err := os.Create("data.json")
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(newTask)
}


func Load() ([]model.Task, error) {
	var tasks []model.Task

	file, err := os.Open("data.json")
	if err != nil {
		if os.IsNotExist(err) {
            return tasks, nil
        }
        return nil, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}