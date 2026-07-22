package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type PortHandler struct {
	portService service.IPortCheckService
}

func NewPortHandler(portService service.IPortCheckService) PortHandler {
	return PortHandler{portService: portService}
}

func (h PortHandler) Check(c *fiber.Ctx) error {
	var request viewmodel.PortCheckRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}

	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := h.portService.Check(c.UserContext(), request.ToServiceInput())
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewPortCheckResponse(result))
}
