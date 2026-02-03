package task

import "errors"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}

}

func (s *Service) CreateTask(task *Task) error {
	if task.Title == "" {
		return errors.New("title is requried")
	}
	return s.repo.Create(task)
}
func (s *Service) GetTask() ([]Task, error) {
	var tasks []Task
	err := s.repo.FindAll(&tasks)
	return tasks, err

}

func (s *Service) CompleteTask(id string) error {

	var task Task
	if err := s.repo.FindById(id, &task); err != nil {
		return err
	}
	task.IsCompleted = true
	return s.repo.Upadate(&task)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
