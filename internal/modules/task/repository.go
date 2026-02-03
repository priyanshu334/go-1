package task

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(task *Task) error {
	return r.db.Create(task).Error
}

func (r *Repository) FindAll(tasks *[]Task) error {
	return r.db.Order("created_at desc").Find(tasks).Error
}
func (r *Repository) FindById(id string, task *Task) error {
	return r.db.First(task, "id=?", id).Error
}

func (r *Repository) Upadate(task *Task) error {
	return r.db.Save(task).Error
}
func (r *Repository) Delete(id string) error {
	return r.db.Delete(&Task{}, "id=?", id).Error
}

func (r *Repository) FindWithQuery(q TaskQuery, tasks *[]Task, total *int64) error {
	db := r.db.Where(&Task{})
	if q.Completed != nil {
		db = db.Where("is_completed=?", *q.Completed)
	}
	if q.Search != nil {
		db = db.Where("title ILike ?", q)
	}
}
