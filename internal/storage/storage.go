package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"velo/internal/models"
)

const (
	VeloDir     = ".velo"
	BacklogFile = "backlog.json"
	StateFile   = "state.json"
)

func GetVeloPath() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, VeloDir), nil
}

func EnsureVeloDir() error {
	path, err := GetVeloPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return os.Mkdir(path, 0755)
	}
	return nil
}

func IsInitialized() bool {
	path, err := GetVeloPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return !os.IsNotExist(err)
}

func SaveBacklog(tasks []models.Task) error {
	path, err := GetVeloPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(path, BacklogFile), data, 0644)
}

func LoadBacklog() ([]models.Task, error) {
	path, err := GetVeloPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(path, BacklogFile))
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Task{}, nil
		}
		return nil, err
	}
	var tasks []models.Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func SaveState(state models.State) error {
	path, err := GetVeloPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(path, StateFile), data, 0644)
}

func LoadState() (models.State, error) {
	path, err := GetVeloPath()
	if err != nil {
		return models.State{}, err
	}
	data, err := os.ReadFile(filepath.Join(path, StateFile))
	if err != nil {
		if os.IsNotExist(err) {
			return models.State{}, nil
		}
		return models.State{}, err
	}
	var state models.State
	err = json.Unmarshal(data, &state)
	return state, err
}

func AddTask(task models.Task) error {
	tasks, err := LoadBacklog()
	if err != nil {
		return err
	}
	tasks = append(tasks, task)
	return SaveBacklog(tasks)
}

func UpdateTask(task models.Task) error {
	tasks, err := LoadBacklog()
	if err != nil {
		return err
	}
	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = task
			return SaveBacklog(tasks)
		}
	}
	return fmt.Errorf("task with ID %s not found", task.ID)
}

func GetTask(id string) (models.Task, error) {
	tasks, err := LoadBacklog()
	if err != nil {
		return models.Task{}, err
	}
	for _, t := range tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return models.Task{}, fmt.Errorf("task with ID %s not found", id)
}
