package controllers

import (
	"errors"
	"log/slog"
	"sort"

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

	// Crédito é acrescentado à lista; falha aqui não pode esconder quem ainda deve.
	if err := c.appendCustomersWithUnusedCredit(&customers); err != nil {
		slog.Warn("em aberto: não foi possível listar clientes só com crédito", "error", err)
	}

	sort.Slice(customers, func(i, j int) bool {
		return customers[i].Name < customers[j].Name
	})

	response := []fiber.Map{}
	credits, err := c.creditByCustomer(customers)
	if err != nil {
		slog.Warn("em aberto: saldo de crédito indisponível; débitos seguem na lista", "error", err)
		credits = map[int]decimal.Decimal{}
	}

	for _, customer := range customers {
		credit := credits[customer.ID]
		if !credit.GreaterThan(decimal.Zero) && customer.CreditBalance.GreaterThan(decimal.Zero) {
			credit = customer.CreditBalance
		}
		response = append(response, c.buildDebitRow(customer, credit))
	}

	return f.JSON(response)
}

func (c *DebitController) appendCustomersWithUnusedCredit(customers *[]models.Customer) error {
	if c.credits == nil {
		return nil
	}
	alreadyListed := make(map[int]struct{}, len(*customers))
	for _, customer := range *customers {
		alreadyListed[customer.ID] = struct{}{}
	}
	creditCustomerIDs, err := c.credits.ListCustomerIDsWithPositiveUnusedBalance()
	if err != nil {
		return err
	}
	extraIDs := make([]int, 0, len(creditCustomerIDs))
	for _, customerID := range creditCustomerIDs {
		if _, ok := alreadyListed[customerID]; ok {
			continue
		}
		extraIDs = append(extraIDs, customerID)
	}
	if len(extraIDs) == 0 {
		return nil
	}
	extras, err := c.credits.ListCustomersByIDs(extraIDs)
	if err != nil {
		return err
	}
	*customers = append(*customers, extras...)
	return nil
}

func (c *DebitController) buildDebitRow(customer models.Customer, credit decimal.Decimal) fiber.Map {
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

	return fiber.Map{
		"customer": fiber.Map{
			"id":   customer.ID,
			"name": customer.Name,
		},
		"total":  customer.Orders.ResidualValue(),
		"credit": credit,
		"orders": orders,
	}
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

	credit := decimal.Zero
	if c.credits != nil {
		balances, balanceErr := c.credits.UnusedBalances([]int{customer.ID})
		if balanceErr != nil {
			return f.Status(fiber.StatusInternalServerError).SendString(balanceErr.Error())
		}
		credit = balances[customer.ID]
	}

	return f.JSON(c.buildDebitRow(*customer, credit))
}
