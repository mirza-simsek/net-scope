package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type WakeOnLANHandler struct {
	wakeOnLANService service.IWakeOnLANService
}

func NewWakeOnLANHandler(wakeOnLANService service.IWakeOnLANService) WakeOnLANHandler {
	return WakeOnLANHandler{wakeOnLANService: wakeOnLANService}
}

func (h WakeOnLANHandler) Wake(c *fiber.Ctx) error {
	var request viewmodel.WakeOnLANRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}

	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := h.wakeOnLANService.Wake(c.UserContext(), request.ToServiceInput())
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewWakeOnLANResponse(result))
}
