package controller

import (
	"entain/domain"
	"entain/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type UserController struct {
	UserService service.UserService
}

// UpdateUserBalance updates the user's balance
// @Summary Update User Balance
// @Description Process a transaction to update the user's balance based on the given user ID
// @Tags User
// @Accept json
// @Produce json
// @Param userId path int64 true "User ID"
// @Param Source-Type header string true "Source type (game, server, payment)"
// @Param body body domain.TransactionRequest true "Transaction request payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /user/{userId}/transaction [post]
func (uc *UserController) UpdateUserBalance(c *gin.Context) {
	idStr := c.Param("userId")
	userID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userId"})
		return
	}

	sourceType := c.GetHeader("Source-Type")
	if sourceType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing Source-Type"})
		return
	}
	if !IsValidSourceType(sourceType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Not Valid Source-Type"})
		return
	}

	var req domain.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	if err := uc.UserService.Process(c.Request.Context(), userID, req, sourceType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// GetUserBalance returns the balance of a user
// @Summary Get User Balance
// @Description Retrieve the balance information of the user by user ID
// @Tags User
// @Accept json
// @Produce json
// @Param userId path int64 true "User ID"
// @Success 200 {object} domain.BalanceResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /user/{userId}/balance [get]
func (uc *UserController) GetUserBalance(c *gin.Context) {
	idStr := c.Param("userId")
	userID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userId"})
		return
	}

	user, err := uc.UserService.GetBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	res := domain.BalanceResponse{
		UserID:  user.ID,
		Balance: user.Balance.StringFixed(2),
	}

	c.JSON(http.StatusOK, res)
}

const (
	SourceGame    = "game"
	SourceServer  = "server"
	SourcePayment = "payment"
)

var AllowedSourceTypes = map[string]struct{}{
	SourceGame:    {},
	SourceServer:  {},
	SourcePayment: {},
}

func IsValidSourceType(v string) bool {
	_, ok := AllowedSourceTypes[v]
	return ok
}
