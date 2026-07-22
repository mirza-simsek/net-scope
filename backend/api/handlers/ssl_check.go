package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type SSLHandler struct {
	sslService service.ISSLCheckService
}

func NewSSLHandler(sslService service.ISSLCheckService) SSLHandler {
	return SSLHandler{sslService: sslService}
}

func (h SSLHandler) Check(c *fiber.Ctx) error {
	var request viewmodel.SSLCheckRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}

	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := h.sslService.Check(c.UserContext(), request.ToServiceInput())
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewSSLCheckResponse(result))
}
