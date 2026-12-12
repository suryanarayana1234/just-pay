package http

import (
	"net/http"

	"upi-payment-system/internal/ports/inbound"

	"github.com/labstack/echo/v4"
)

type RegistrationHandler struct {
	registrationService inbound.RegistrationUseCase
}

func NewRegistrationHandler(
	registrationService inbound.RegistrationUseCase,
) *RegistrationHandler {
	return &RegistrationHandler{
		registrationService: registrationService,
	}
}

type startRegistrationRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type verifyRegistrationOTPRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

func (h *RegistrationHandler) StartRegistration(c echo.Context) error {
	var req startRegistrationRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	input := inbound.RegisterUserInput{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}

	if err := h.registrationService.StartRegistration(c.Request().Context(), input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Registration OTP sent to your email",
	})
}

func (h *RegistrationHandler) VerifyRegistrationOTP(c echo.Context) error {
	var req verifyRegistrationOTPRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	input := inbound.VerifyRegistrationOTPInput{
		Email: req.Email,
		OTP:   req.OTP,
	}

	if err := h.registrationService.VerifyRegistrationOTP(c.Request().Context(), input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Email verified and registration completed successfully",
	})
}
