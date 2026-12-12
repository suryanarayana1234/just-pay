package http

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"upi-payment-system/internal/application"
	"upi-payment-system/internal/ports/inbound"
)

type PaymentHandler struct {
	paymentService inbound.PaymentUseCase
}

func NewPaymentHandler(
	paymentService inbound.PaymentUseCase,
) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
	}
}

// handlePaymentError converts application errors into HTTP responses.
func handlePaymentError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, application.ErrInvalidInput):
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, application.ErrNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, application.ErrForbidden):
		return c.JSON(http.StatusForbidden, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, application.ErrConflict):
		return c.JSON(http.StatusConflict, map[string]string{
			"error": "resource conflict",
		})

	case errors.Is(err, application.ErrInsufficientFunds):
		return c.JSON(http.StatusUnprocessableEntity, map[string]string{
			"error": "insufficient funds",
		})

	default:
		// Do not expose internal database or infrastructure errors.
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "An unexpected error occurred",
		})
	}
}

// SendPayment handles a simulated money transfer.
func (h *PaymentHandler) SendPayment(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
	}

	var request struct {
		ReceiverUPIID string `json:"receiver_upi_id"`
		AmountPaise   int64  `json:"amount_paise"`
		Description   string `json:"description"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	idempotencyKey := strings.TrimSpace(
		c.Request().Header.Get("Idempotency-Key"),
	)

	if idempotencyKey == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Idempotency-Key header is required",
		})
	}

	input := inbound.SendPaymentInput{
		UserID:         userID,
		ReceiverUPIID:  request.ReceiverUPIID,
		AmountPaise:    request.AmountPaise,
		Description:    request.Description,
		IdempotencyKey: idempotencyKey,
	}

	transaction, err := h.paymentService.SendPayment(
		c.Request().Context(),
		input,
	)
	if err != nil {
		return handlePaymentError(c, err)
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message":     "Payment successful",
		"transaction": transaction,
	})
}

// TopUpWallet handles a simulated wallet top-up.
func (h *PaymentHandler) TopUpWallet(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
	}

	var request struct {
		AmountPaise int64 `json:"amount_paise"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	idempotencyKey := strings.TrimSpace(
		c.Request().Header.Get("Idempotency-Key"),
	)

	if idempotencyKey == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Idempotency-Key header is required",
		})
	}

	input := inbound.TopUpWalletInput{
		UserID:         userID,
		AmountPaise:    request.AmountPaise,
		IdempotencyKey: idempotencyKey,
	}

	transaction, err := h.paymentService.TopUpWallet(
		c.Request().Context(),
		input,
	)
	if err != nil {
		return handlePaymentError(c, err)
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message":     "Wallet top-up successful",
		"transaction": transaction,
	})
}

// GetPaymentHistory returns the authenticated user's payment history.
func (h *PaymentHandler) GetPaymentHistory(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
	}

	limit := 20
	offset := 0
	fromDate := strings.TrimSpace(c.QueryParam("from_date"))
toDate := strings.TrimSpace(c.QueryParam("to_date"))

	if value := c.QueryParam("limit"); value != "" {
		parsedLimit, err := strconv.Atoi(value)
		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Limit must be between 1 and 100",
			})
		}
		limit = parsedLimit
	}

	if value := c.QueryParam("offset"); value != "" {
		parsedOffset, err := strconv.Atoi(value)
		if err != nil || parsedOffset < 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Offset must be zero or greater",
			})
		}
		offset = parsedOffset
	}

	transactions, err := h.paymentService.GetPaymentHistory(
    c.Request().Context(),
    userID,
    limit,
    offset,
    fromDate,
    toDate,
)
	if err != nil {
		return handlePaymentError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"transactions": transactions,
		"pagination": map[string]int{
			"limit":  limit,
			"offset": offset,
		},
	})
}

// GetPayment returns details of a transaction belonging to the authenticated user.
func (h *PaymentHandler) GetPayment(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
	}

	transactionID := strings.TrimSpace(c.Param("id"))

	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Transaction ID is required",
		})
	}

	transaction, err := h.paymentService.GetPayment(
		c.Request().Context(),
		userID,
		transactionID,
	)
	if err != nil {
		return handlePaymentError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"transaction": transaction,
	})
}

// ReversePayment reverses a previously completed simulated payment.
func (h *PaymentHandler) ReversePayment(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
	}

	transactionID := strings.TrimSpace(c.Param("id"))

	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Transaction ID is required",
		})
	}

	var request struct {
		Reason string `json:"reason"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	reason := strings.TrimSpace(request.Reason)

	if reason == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Reversal reason is required",
		})
	}

	err := h.paymentService.ReversePayment(
		c.Request().Context(),
		userID,
		transactionID,
		reason,
	)
	if err != nil {
		return handlePaymentError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message":        "Payment reversed successfully",
		"transaction_id": transactionID,
		"status":         "REVERSED",
	})
}
