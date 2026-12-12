package http

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"upi-payment-system/internal/ports/inbound"
)

type AuthHandler struct {
	userService inbound.UserUseCase
}

func NewAuthHandler(userService inbound.UserUseCase) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

type LoginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`

	// Backward compatibility with the previous email field.
	Email string `json:"email"`
}

func (h *AuthHandler) Login(c echo.Context) error {
	var request LoginRequest

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	identifier := strings.TrimSpace(request.Identifier)

	if identifier == "" {
		identifier = strings.TrimSpace(request.Email)
	}

	if identifier == "" || request.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Email or phone number and password are required",
		})
	}

	token, err := h.userService.Login(
		c.Request().Context(),
		identifier,
		request.Password,
	)

	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid email/phone number or password",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":      "Login successful",
		"access_token": token,
		"token_type":   "Bearer",
	})
}
