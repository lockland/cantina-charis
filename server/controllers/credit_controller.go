package controllers

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/service"
	"github.com/shopspring/decimal"
)

type CreditController struct {
	credits *service.CreditService
}

func NewCreditController(credits *service.CreditService) CreditController {
	return CreditController{credits: credits}
}

type grantCreditBody struct {
	CustomerID int             `json:"customer_id"`
	Amount     decimal.Decimal `json:"amount"`
}

type useCreditBody struct {
	Amount decimal.Decimal `json:"amount"`
}

func (c *CreditController) GetCredits(f fiber.Ctx) error {
	lists, err := c.credits.ListCreditPositions()
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return f.JSON(lists)
}

func (c *CreditController) GrantCredit(f fiber.Ctx) error {
	var body grantCreditBody
	if err := f.Bind().Body(&body); err != nil {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo inválido"})
	}
	if body.CustomerID <= 0 {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cliente inválido"})
	}
	err := c.credits.GrantCustomerCredit(body.CustomerID, body.Amount)
	if err != nil {
		return respondCreditError(f, err)
	}
	return f.JSON(fiber.Map{
		"customer_id": body.CustomerID,
		"amount":      body.Amount,
	})
}

func (c *CreditController) UseCredit(f fiber.Ctx) error {
	customerID := fiber.Params[int](f, "customer_id")
	if customerID <= 0 {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cliente inválido"})
	}
	var body useCreditBody
	if err := f.Bind().Body(&body); err != nil {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Corpo inválido"})
	}
	applied, err := c.credits.UseCustomerCredit(customerID, body.Amount)
	if err != nil {
		return respondCreditError(f, err)
	}
	return f.JSON(fiber.Map{
		"customer_id":    customerID,
		"amount_applied": applied,
	})
}

func respondCreditError(f fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrCreditCustomerNotFound):
		return f.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Cliente não encontrado"})
	case errors.Is(err, service.ErrEventClosed):
		return respondEventClosedJSON(f)
	case errors.Is(err, service.ErrCreditAmountNotPositive):
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "O valor do crédito precisa ser maior que zero"})
	case errors.Is(err, service.ErrCreditInsufficient):
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "O saldo de crédito não cobre esse valor"})
	case errors.Is(err, service.ErrCreditNoOutstanding):
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Não há pedidos em aberto para este cliente"})
	default:
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
}
