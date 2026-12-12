package http

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"upi-payment-system/internal/ports/inbound"
)

type UserProfileHandler struct {
	userService inbound.UserUseCase
}

func NewUserProfileHandler(userService inbound.UserUseCase) *UserProfileHandler {
	return &UserProfileHandler{
		userService: userService,
	}
}

func (h *UserProfileHandler) GetProfile(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
	}

	user, err := h.userService.GetProfile(
		c.Request().Context(),
		userID,
	)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user": user,
	})
}
