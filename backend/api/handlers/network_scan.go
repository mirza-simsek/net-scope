package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type NetworkScanHandler struct {
	networkScanService service.INetworkScanService
}

func NewNetworkScanHandler(networkScanService service.INetworkScanService) NetworkScanHandler {
	return NetworkScanHandler{networkScanService: networkScanService}
}

func (h NetworkScanHandler) Scan(c *fiber.Ctx) error {
	var request viewmodel.NetworkScanRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}

	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := h.networkScanService.Scan(c.UserContext(), request.ToServiceInput())
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewNetworkScanResponse(result))
}

func (h NetworkScanHandler) LocalNetwork(c *fiber.Ctx) error {
	result, err := h.networkScanService.FindLocalNetwork()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewLocalNetworkResponse(result))
}
