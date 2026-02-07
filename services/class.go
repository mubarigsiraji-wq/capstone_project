package services

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mubarik-Siraji/capstone-project/constants"
	"github.com/Mubarik-Siraji/capstone-project/dtos"
	"github.com/Mubarik-Siraji/capstone-project/models"
	"github.com/Mubarik-Siraji/capstone-project/repository"
)

type ClassService struct {
	classrepo repository.Classrepo
}

func NewClassService(repo *repository.Classrepo) *ClassService {
	return &ClassService{
		classrepo: *repo,
	}
}

func (svc *ClassService) CreateClass(data dtos.CreateClassRequestDTO) (int, models.Class, error) {
	var newClass = models.Class{
		Title:        data.Title,
		AcademicYear: data.AcademicYear,
	}
	err := svc.classrepo.CreateClass(newClass)
	if err != nil {
		slog.Error("failed to register a class", "error", err.Error())
		return http.StatusInternalServerError, models.Class{}, errors.New(constants.DefualtErrorMsg)
	}
	return http.StatusCreated, newClass, nil
}


func (svc *ClassService) FindAll() (int, []models.Class,  error) {
	data, err := svc.classrepo.FindAll()
	if err != nil {
		slog.Error("failed to retrieve all classes", "error", err.Error())
		return  http.StatusInternalServerError, nil, err
	}
	return http.StatusOK, data, nil
}


func (svc *ClassService) FindByID(id uint) (int, models.Class, error) {
	data, err := svc.classrepo.FindByID(id)
	if err != nil {
		slog.Error("ma jiro classka aad rabtaa", "error", err.Error())
		return  http.StatusInternalServerError, models.Class{}, err
	}
	return http.StatusOK, data, nil
}
