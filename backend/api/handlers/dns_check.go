package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type DNSHandler struct {
	dnsService service.IDNSCheckService
}

func NewDNSHandler(dnsService service.IDNSCheckService) DNSHandler {
	return DNSHandler{dnsService: dnsService}
}

func (h DNSHandler) Check(c *fiber.Ctx) error {
	var request viewmodel.DNSCheckRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}

	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := h.dnsService.Check(c.UserContext(), request.ToServiceInput())
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewDNSCheckResponse(result))
}
