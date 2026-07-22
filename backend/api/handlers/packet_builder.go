package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type PacketBuilderHandler struct {
	packetBuilderService service.IPacketBuilderService
}

func NewPacketBuilderHandler(packetBuilderService service.IPacketBuilderService) PacketBuilderHandler {
	return PacketBuilderHandler{packetBuilderService: packetBuilderService}
}

func (h PacketBuilderHandler) Interfaces(c *fiber.Ctx) error {
	interfaces, err := h.packetBuilderService.ListInterfaces()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewPacketBuilderInterfacesResponse(interfaces))
}

func (h PacketBuilderHandler) ResolveMac(c *fiber.Ctx) error {
	var request viewmodel.ResolveMacRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}

	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := h.packetBuilderService.ResolveMAC(c.UserContext(), request.ToServiceInput())
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewResolveMacResponse(result))
}

func (h PacketBuilderHandler) Build(c *fiber.Ctx) error {
	var request viewmodel.BuildPacketRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "geçersiz istek gövdesi")
	}

	if err := request.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := h.packetBuilderService.BuildAndSend(c.UserContext(), request.ToServiceInput())
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewBuildPacketResponse(result))
}
