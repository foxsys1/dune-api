package handlers

import (
	"net/http"
	"dune-api/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"dune-api/utils"
)

type SignupRequest struct {
	Codename string `json:"codename" binding:"required,min=3,max=20"`
	House string `json:"house" binding:"required,oneof=atreides harkonnen fremen corrino"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type LoginRequest struct {
	Codename string `json:"codename" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthHandler struct {
	DB *gorm.DB
	jwtSecret []byte
}

func NewAuthHandler(db *gorm.DB, secret []byte) *AuthHandler {
	return &AuthHandler{
		DB: db,
		jwtSecret: secret,
	}
}

func (a *AuthHandler) RegisterAgent(c *gin.Context) {
	var signReq SignupRequest
	if err := c.ShouldBindJSON(&signReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "malformed json"})
		return
	}
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(signReq.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to hash password"})
		return
	}
	agent := models.Agent{
		Codename: signReq.Codename,
		House: signReq.House,
		PasswordHash: string(hashBytes),
	}
	if err := a.DB.WithContext(c.Request.Context()).Create(&agent).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"err": "username already exists"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "agent succesfully registered", "agent": agent.Codename})
}

func (a *AuthHandler) LoginAgent(c *gin.Context) {
	var logReq LoginRequest
	if err := c.ShouldBindJSON(&logReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "malformed json"})
		return
	}
	var agent models.Agent
	if err := a.DB.WithContext(c.Request.Context()).Where("codename = ?", logReq.Codename).First(&agent).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"err": "username or password was wrong"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(agent.PasswordHash), []byte(logReq.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"err": "username or password was wrong"})
		return
	}
	token, err := utils.GenerateToken(agent.ID, agent.Codename, agent.House, a.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to generate JWT"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (a *AuthHandler) GetAgent(c *gin.Context) {
	var agent models.Agent
	agent_id := c.GetUint("agent_id")
	if err := a.DB.WithContext(c.Request.Context()).First(&agent, agent_id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to fetch agent info"})
		return
	}
	c.JSON(http.StatusOK, agent)
}