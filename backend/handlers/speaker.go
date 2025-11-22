package handlers

import (
	"net/http"

	"appdirect-workshop-backend/services"

	"github.com/gin-gonic/gin"
)

type SpeakerHandler struct {
	service *services.SpeakerService
}

func NewSpeakerHandler(service *services.SpeakerService) *SpeakerHandler {
	return &SpeakerHandler{service: service}
}

func (h *SpeakerHandler) Create(c *gin.Context) {
	var speaker services.Speaker
	if err := c.ShouldBindJSON(&speaker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Create(c.Request.Context(), &speaker)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create speaker"})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *SpeakerHandler) GetAll(c *gin.Context) {
	speakers, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch speakers"})
		return
	}

	c.JSON(http.StatusOK, speakers)
}

func (h *SpeakerHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	speaker, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Speaker not found"})
		return
	}

	c.JSON(http.StatusOK, speaker)
}

func (h *SpeakerHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Update(c.Request.Context(), id, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update speaker"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *SpeakerHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete speaker"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Speaker deleted successfully"})
}

