package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

// RespondWithClientFacingHTTPError writes a safe body for the client.
// The Fiber logger keeps err.Error() on the access log line.
func RespondWithClientFacingHTTPError(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var fiberError *fiber.Error
	if errors.As(err, &fiberError) {
		code = fiberError.Code
	}

	c.Set(fiber.HeaderContentType, fiber.MIMETextPlainCharsetUTF8)
	if fiberError != nil {
		switch code {
		case fiber.StatusUnauthorized:
			return c.Status(code).SendString("Unauthorized")
		case fiber.StatusForbidden:
			return c.Status(code).SendString("Forbidden")
		default:
			return c.Status(code).SendString(fiberError.Message)
		}
	}
	return c.Status(code).SendString("Internal Server Error")
}
