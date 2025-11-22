package handlers

import (
	"net/http"

	"appdirect-workshop-backend/services"

	"github.com/gin-gonic/gin"
)

type AttendeeHandler struct {
	service *services.AttendeeService
}

func NewAttendeeHandler(service *services.AttendeeService) *AttendeeHandler {
	return &AttendeeHandler{service: service}
}

type RegisterRequest struct {
	Name        string `json:"name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Designation string `json:"designation" binding:"required"`
}

func (h *AttendeeHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attendee := &services.Attendee{
		Name:        req.Name,
		Email:       req.Email,
		Designation: req.Designation,
	}

	result, err := h.service.Create(c.Request.Context(), attendee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register attendee"})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *AttendeeHandler) GetAll(c *gin.Context) {
	attendees, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendees"})
		return
	}

	c.JSON(http.StatusOK, attendees)
}

func (h *AttendeeHandler) GetCount(c *gin.Context) {
	count, err := h.service.GetCount(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get count"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *AttendeeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete attendee"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Attendee deleted successfully"})
}

func (h *AttendeeHandler) GetStats(c *gin.Context) {
	stats, err := h.service.GetStatsByDesignation(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats"})
		return
	}

	// Convert map to array
	result := make([]gin.H, 0, len(stats))
	for designation, count := range stats {
		result = append(result, gin.H{
			"designation": designation,
			"count":       count,
		})
	}

	c.JSON(http.StatusOK, result)
}

