package handler

import (
	"errors"
	"net/http"
	"strconv"

	"learning_go/internal/middleware"
	"learning_go/internal/models"
	"learning_go/internal/repository"
	"learning_go/internal/service"
)

type TaskHandler struct {
	service service.TaskService
}

func NewTaskHandler(svc service.TaskService) *TaskHandler {
	return &TaskHandler{service: svc}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateTaskRequest
	if err := ReadJSON(w, r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request payload: "+err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	task, err := h.service.Create(r.Context(), userID, req.Title, req.Description)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to create task")
		return
	}

	WriteJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Parse optional status filter
	statusStr := r.URL.Query().Get("status")
	var status *models.TaskStatus
	if statusStr != "" {
		s := models.TaskStatus(statusStr)
		if !s.IsValid() {
			WriteError(w, http.StatusBadRequest, "invalid status query filter")
			return
		}
		status = &s
	}

	// Parse pagination values
	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil {
			limit = val
		}
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		if val, err := strconv.Atoi(offsetStr); err == nil {
			offset = val
		}
	}

	tasks, total, err := h.service.List(r.Context(), userID, status, limit, offset)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch tasks")
		return
	}

	// Wrap in a pagination response object
	response := map[string]interface{}{
		"tasks":  tasks,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}

	WriteJSON(w, http.StatusOK, response)
}

func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Retrieve Path Value (Go 1.22+ native pattern matcher)
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		WriteError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	task, err := h.service.GetByID(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			WriteError(w, http.StatusNotFound, "task not found")
			return
		}
		if errors.Is(err, service.ErrUnauthorizedAccess) {
			WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, "failed to retrieve task")
		return
	}

	WriteJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		WriteError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	var req models.UpdateTaskRequest
	if err := ReadJSON(w, r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request payload: "+err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	task, err := h.service.Update(r.Context(), userID, id, req)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			WriteError(w, http.StatusNotFound, "task not found")
			return
		}
		if errors.Is(err, service.ErrUnauthorizedAccess) {
			WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, "failed to update task")
		return
	}

	WriteJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		WriteError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	err = h.service.Delete(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			WriteError(w, http.StatusNotFound, "task not found")
			return
		}
		if errors.Is(err, service.ErrUnauthorizedAccess) {
			WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, "failed to delete task")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"message": "task deleted successfully"})
}
