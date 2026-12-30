package handlers

import (
	"dune-api/models"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SpiceRequest struct {
	Sector string `json:"sector" binding:"required,min=2,max=60"`
	SpiceKg int `json:"spice_kg" binding:"required,gt=0"`
	SandwormSpotted bool `json:"sandworm_spotted"`
}

func (a *AuthHandler) StoreSpice(c *gin.Context) {
	var spiceReq SpiceRequest
	if err := c.ShouldBindJSON(&spiceReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "malformed json"})
		return
	}
	agent_id := c.GetUint("agent_id")
	spice := models.SpiceLog{
		AgentID: agent_id,
		Sector: spiceReq.Sector,
		SpiceKg: spiceReq.SpiceKg,
		SandwormSpotted: spiceReq.SandwormSpotted,
	}
	if err := a.DB.WithContext(c.Request.Context()).Create(&spice).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to create spicelog"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "spicelog succesfully created", "agent_id": agent_id})
}

func (a *AuthHandler) GetSpice (c *gin.Context) {
	agent_id := c.GetUint("agent_id")
	var spiceLog []models.SpiceLog
	if err := a.DB.WithContext(c.Request.Context()).Where("agent_id = ?", agent_id).Find(&spiceLog).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNoContent, gin.H{"err": "no spicelog found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to fetch spicelog"})
		return
	}
	c.JSON(http.StatusOK, spiceLog)
}

func (a *AuthHandler) DeleteSpice (c *gin.Context) {
	agent_id := c.GetUint("agent_id")
	stringId := c.Param("id")
	id, _ := strconv.Atoi(stringId)
	res := a.DB.WithContext(c.Request.Context()).Where("id = ? AND agent_id = ?", id, agent_id).Delete(&models.SpiceLog{})
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"err": "id not found, or the spicelog belongs to another agent"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("succesfully deleted id number: %d", id)})
}

