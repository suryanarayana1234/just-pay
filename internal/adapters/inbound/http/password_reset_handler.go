package http

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"upi-payment-system/internal/domain"
	"upi-payment-system/internal/ports/inbound"
)

type PasswordResetHandler struct {
	passwordResetService inbound.PasswordResetUseCase
}

func NewPasswordResetHandler(
	passwordResetService inbound.PasswordResetUseCase,
) *PasswordResetHandler {
	return &PasswordResetHandler{
		passwordResetService: passwordResetService,
	}
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type VerifyResetOTPRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email"`
	OTP         string `json:"otp"`
	NewPassword string `json:"new_password"`
}

// POST /api/v1/auth/forgot-password
func (h *PasswordResetHandler) RequestOTP(c echo.Context) error {
	var request ForgotPasswordRequest

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if strings.TrimSpace(request.Email) == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Email is required",
		})
	}

	err := h.passwordResetService.RequestPasswordReset(
		c.Request().Context(),
		inbound.RequestPasswordResetInput{
			Email: request.Email,
		},
	)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Invalid email",
			})
		}

		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Unable to process password reset request",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "If the email is registered, a password reset OTP will be sent.",
	})
}

// POST /api/v1/auth/verify-reset-otp
func (h *PasswordResetHandler) VerifyOTP(c echo.Context) error {
	var request VerifyResetOTPRequest

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if strings.TrimSpace(request.Email) == "" ||
		strings.TrimSpace(request.OTP) == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Email and OTP are required",
		})
	}

	err := h.passwordResetService.VerifyPasswordResetOTP(
		c.Request().Context(),
		inbound.VerifyPasswordResetOTPInput{
			Email: request.Email,
			OTP:   request.OTP,
		},
	)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Invalid input",
			})
		}

		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid or expired OTP",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "OTP verified successfully",
	})
}

// POST /api/v1/auth/reset-password
func (h *PasswordResetHandler) ResetPassword(c echo.Context) error {
	var request ResetPasswordRequest

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if strings.TrimSpace(request.Email) == "" ||
		strings.TrimSpace(request.OTP) == "" ||
		request.NewPassword == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Email, OTP and new password are required",
		})
	}

	err := h.passwordResetService.ResetPassword(
		c.Request().Context(),
		inbound.ResetPasswordInput{
			Email:       request.Email,
			OTP:         request.OTP,
			NewPassword: request.NewPassword,
		},
	)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "New password must contain at least 8 characters",
			})
		}

		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid or expired OTP, or password reset failed",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Password reset successfully",
	})
}
