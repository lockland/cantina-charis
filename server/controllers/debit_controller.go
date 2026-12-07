package controllers

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/service"
	"github.com/shopspring/decimal"
)

type DebitController struct {
	debits  *service.DebitService
	credits *service.CreditService
}

func NewDebitController(debits *service.DebitService, credits *service.CreditService) DebitController {
	return DebitController{debits: debits, credits: credits}
}

type payDebitsBody struct {
	PaidValue decimal.Decimal `json:"paid_value"`
}

func (c *DebitController) GetDebits(f fiber.Ctx) error {
	var customers []models.Customer

	err := c.debits.ListCustomersWithOpenOrders(&customers)
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	response := []fiber.Map{}
	credits, err := c.creditByCustomer(customers)
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	for _, customer := range customers {
		orders := []fiber.Map{}
		for _, order := range customer.Orders {
			orderDate := order.CreatedAt

			if order.CreatedAt.Before(order.Event.CreatedAt) {
				orderDate = order.Event.CreatedAt
			}

			orders = append(orders, fiber.Map{
				"order_id":     order.ID,
				"event_name":   order.Event.Name,
				"order_date":   orderDate,
				"order_amount": order.OrderAmount,
				"paid_value":   order.PaidValue,
			})
		}

		response = append(response, fiber.Map{
			"customer": fiber.Map{
				"id":   customer.ID,
				"name": customer.Name,
			},
			"total":  customer.Orders.ResidualValue(),
			"credit": credits[customer.ID],
			"orders": orders,
		})
	}

	return f.JSON(response)
}

func (c *DebitController) creditByCustomer(customers []models.Customer) (map[int]decimal.Decimal, error) {
	if c.credits == nil || len(customers) == 0 {
		return map[int]decimal.Decimal{}, nil
	}
	ids := make([]int, 0, len(customers))
	for _, customer := range customers {
		ids = append(ids, customer.ID)
	}
	return c.credits.UnusedBalances(ids)
}

func (c *DebitController) PayDebits(f fiber.Ctx) error {
	customerID := fiber.Params[int](f, "customer_id")
	if customerID <= 0 {
		return f.Status(401).SendString("Invalid id")
	}

	var body payDebitsBody
	if err := f.Bind().Body(&body); err != nil {
		return f.Status(401).SendString("Invalid id or body")
	}

	zero := decimal.NewFromInt(0)
	if body.PaidValue.LessThan(zero) {
		return f.Status(fiber.StatusBadRequest).SendString("paid_value must not be negative")
	}

	customer, err := c.debits.PayCustomerDebits(customerID, body.PaidValue)
	if err != nil {
		if errors.Is(err, service.ErrDebitCustomerNotFound) {
			return f.Status(fiber.StatusNotFound).SendString("Customer not found")
		}
		if errors.Is(err, service.ErrDebitNoOutstandingWithPayment) {
			return f.Status(fiber.StatusBadRequest).SendString("No outstanding orders for this customer")
		}
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	orders := []fiber.Map{}
	for _, order := range customer.Orders {
		orderDate := order.CreatedAt

		if order.CreatedAt.Before(order.Event.CreatedAt) {
			orderDate = order.Event.CreatedAt
		}

		orders = append(orders, fiber.Map{
			"order_id":     order.ID,
			"event_name":   order.Event.Name,
			"order_date":   orderDate,
			"order_amount": order.OrderAmount,
			"paid_value":   order.PaidValue,
		})
	}

	credit := decimal.Zero
	if c.credits != nil {
		balances, balanceErr := c.credits.UnusedBalances([]int{customer.ID})
		if balanceErr != nil {
			return f.Status(fiber.StatusInternalServerError).SendString(balanceErr.Error())
		}
		credit = balances[customer.ID]
	}

	response := fiber.Map{
		"customer": fiber.Map{
			"id":   customer.ID,
			"name": customer.Name,
		},
		"total":  customer.Orders.ResidualValue(),
		"credit": credit,
		"orders": orders,
	}

	return f.JSON(response)
}
