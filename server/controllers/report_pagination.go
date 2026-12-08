package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/pagination"
)

func reportPageParams(f fiber.Ctx) pagination.Params {
	return pagination.FromQueryValues(f.Query("page"), f.Query("page_size"))
}