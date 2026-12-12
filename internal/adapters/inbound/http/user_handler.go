package http

import (
	"net/http"
	"net/url"

	"github.com/labstack/echo/v4"

	"upi-payment-system/internal/ports/inbound"
)

type AccountHandler struct {
	accountService inbound.AccountUseCase
}

func NewAccountHandler(accountService inbound.AccountUseCase) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

type CreateAccountRequest struct {
	UPIID string `json:"upi_id"`
}

func (h *AccountHandler) CreateAccount(c echo.Context) error {
	var request CreateAccountRequest

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Get authenticated user ID from JWT middleware.
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
	}

	account, err := h.accountService.CreateAccount(
		c.Request().Context(),
		inbound.CreateAccountInput{
			UserID: userID,
			UPIID:  request.UPIID,
		},
	)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Account created successfully",
		"account": account,
	})
}

func (h *AccountHandler) GetBalance(c echo.Context) error {
	// Get the authenticated user ID from JWT middleware.
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
	}

	// Get the user's account balance.
	balancePaise, err := h.accountService.GetBalanceForUser(
		c.Request().Context(),
		userID,
	)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"balance_paise":  balancePaise,
		"balance_rupees": float64(balancePaise) / 100,
		"currency":       "INR",
	})
}

func (h *AccountHandler) ResolveUPIID(c echo.Context) error {
	// Get the UPI ID from the URL.
	upiID := c.Param("upiID")

	// Decode URL-encoded characters such as %40 into @.
	decodedUPIID, err := url.PathUnescape(upiID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid UPI ID format",
		})
	}

	// Resolve the decoded UPI ID.
	account, err := h.accountService.ResolveUPIID(
		c.Request().Context(),
		decodedUPIID,
	)

	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "UPI ID not found",
		})
	}

	// Return only public recipient information.
	return c.JSON(http.StatusOK, map[string]string{
		"upi_id":   account.UPIID,
		"currency": account.Currency,
		"message":  "UPI ID found",
	})
}

func (h *AccountHandler) GetMyAccount(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)

	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
	}

	account, err := h.accountService.GetAccountForUser(
		c.Request().Context(),
		userID,
	)

	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Account not found",
		})
	}

	// Return only the authenticated user's account information.
	return c.JSON(http.StatusOK, map[string]interface{}{
		"account_id": account.ID,
		"upi_id":     account.UPIID,
		"currency":   account.Currency,
	})
}
