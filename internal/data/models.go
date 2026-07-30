package data

import (
	"database/sql"
	"errors"
)

var (
	ErrRecordNotFound = errors.New("record not found")
	ErrEditConflict   = errors.New("edit conflict")
)

type Models struct {
	Tasks interface {
		GetAll(title string, status string, priority string, tags []string, filters Filters) ([]*Task, Metadata, error)
		Insert(task *Task) error
		Get(id int64) (*Task, error)
		Update(task *Task) error
		Delete(id int64) error
	}
	Permissions PermissionModel
	Tokens      TokenModel
	Users       UserModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Tasks:       TaskModel{DB: db},
		Permissions: PermissionModel{DB: db},
		Tokens:      TokenModel{DB: db},
		Users:       UserModel{DB: db},
	}
}

func NewMockModels() Models {
	return Models{
		Tasks: MockTaskModel{},
	}
}
