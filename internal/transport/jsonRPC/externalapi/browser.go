package externalapi

import (
	customhandlers "github.com/ARM-auto-place/auth/internal/transport/custom-handels"
	"github.com/gofiber/fiber/v2"
)

// Browser fetch cannot send the JSON body required by the legacy GET route.
func (s *Server) RegisterBrowserCheckCode() {
	s.Fiber().Post("/api/auth/v1/checkCode", func(c *fiber.Ctx) error {
		var req requestExternalapiCheckCode
		if err := c.BodyParser(&req); err != nil || req.Email == "" || req.Code == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "errorText": "email and code required"})
		}
		return customhandlers.CheckCode(c, s.Externalapi().Service(), req.Email, req.Code)
	})
}
