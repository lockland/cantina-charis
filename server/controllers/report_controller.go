package controllers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/service"
)

type ReportController struct {
	reports *service.ReportService
}

func NewReportController(reports *service.ReportService) ReportController {
	return ReportController{reports: reports}
}

func (c *ReportController) GetSummaries(f fiber.Ctx) error {
	result, err := c.reports.ListEventSummariesPage(reportPageParams(f))
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return f.JSON(result)
}

func (c *ReportController) GetBalance(f fiber.Ctx) error {
	lastDays := 7
	if v := fiber.Params[int](f, "lastDays"); v > 0 {
		lastDays = v
	}

	currentTime := time.Now()
	daysAgo := currentTime.Add(time.Hour * -1 * 24 * time.Duration(lastDays))
	fromDate := daysAgo.Format("2006-01-02")
	result, err := c.reports.ListBalanceSinceDayPage(fromDate, reportPageParams(f))
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return f.JSON(result)
}

func (c *ReportController) GetConsumption(f fiber.Ctx) error {
	customerID := fiber.Params[int](f, "customer_id")
	if customerID <= 0 {
		return f.Status(401).SendString("Invalid id")
	}

	result, err := c.reports.ListConsumptionByCustomerPage(customerID, reportPageParams(f))
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return f.JSON(result)
}

const dateLayout = "2006-01-02"

func (c *ReportController) GetOutgoingsByDateRange(f fiber.Ctx) error {
	fromStr, toStr := f.Query("from"), f.Query("to")
	if fromStr == "" || toStr == "" {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "query params 'from' and 'to' (YYYY-MM-DD) are required"})
	}
	from, errFrom := time.Parse(dateLayout, fromStr)
	to, errTo := time.Parse(dateLayout, toStr)
	if errFrom != nil || errTo != nil {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "datas inválidas; use YYYY-MM-DD"})
	}
	if to.Before(from) {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "'to' deve ser >= 'from'"})
	}
	toEnd := to.Add(24 * time.Hour)

	page, err := c.reports.OutgoingReportRowsInRangePage(from, toEnd, reportPageParams(f))
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return f.JSON(page)
}

func (c *ReportController) GetSoldProductsByEvent(f fiber.Ctx) error {
	eventID := fiber.Params[int](f, "event_id")
	if eventID <= 0 {
		return f.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "event_id inválido"})
	}
	page, err := c.reports.ListSoldProductsByEventPage(eventID, reportPageParams(f))
	if err != nil {
		return f.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return f.JSON(page)
}
