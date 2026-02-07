package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Mubarik-Siraji/capstone-project/dtos"
	"github.com/Mubarik-Siraji/capstone-project/infra"
	"github.com/Mubarik-Siraji/capstone-project/repository"
	"github.com/Mubarik-Siraji/capstone-project/services"
	"github.com/gin-gonic/gin"
)

type ClassHandler struct {
	classService *services.ClassService
}

func RegisterClassHandler() *ClassHandler {
	classRepo := repository.NewClassRepo(infra.ConnectDB())
	classService := services.NewClassService(classRepo)

	return &ClassHandler{
		classService: classService,
	}
}

func (h *ClassHandler) CreateClass(c *gin.Context) {
	var requestBody dtos.CreateClassRequestDTO

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "Invalid request body",
			"is_success": false,
		})
		return
	}

	statusCode, newClass, err := h.classService.CreateClass(requestBody)
	if err != nil {
		slog.Error("failed to create class", "error", err.Error())
		c.JSON(statusCode, gin.H{
			"message":    err.Error(),
			"is_success": false,
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"message":    "Class created successfully",
		"is_success": true,
		"data":       newClass,
	})
}

func (h *ClassHandler) FindAll(c *gin.Context) {
	status, data, err := h.classService.FindAll()
	if err != nil {
		slog.Error("failed to retrieve all classes", "error", err.Error())
		c.JSON(status, gin.H{
			"message":    err.Error(),
			"is_success": false,
		})
		return
	}
	c.JSON(status, gin.H{
		"message":    "Classes retrieved successfully",
		"is_success": true,
		"data":       data,
	})
}

func (h *ClassHandler) FindByID(c *gin.Context) {
	idSstr := c.Param("classId")
	id, err := strconv.Atoi(idSstr)
	if err != nil {
			slog.Error("failed to get class id param", "error", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"message":    "failed to get class id param",
			"is_success": false,
			"error":      err.Error(),
		})
		return
	}
	h.classService.FindByID(uint(id))
	statusCode, class, err := h.classService.FindByID(uint(id))
	if err != nil {
		c.JSON(statusCode, gin.H{
			"message":    err.Error(),
			"is_success": false,
		})
		return
	}
	c.JSON(statusCode, gin.H{
		"message":    "Class retrieved successfully",
		"is_success": true,
		"data":       class,
	})
}
