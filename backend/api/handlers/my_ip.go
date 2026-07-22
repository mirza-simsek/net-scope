package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type MyIPHandler struct {
	myIPService service.IMyIPService
}

func NewMyIPHandler(myIPService service.IMyIPService) MyIPHandler {
	return MyIPHandler{myIPService: myIPService}
}

func (h MyIPHandler) Me(c *fiber.Ctx) error {
	result, err := h.myIPService.Lookup(c.UserContext())
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}

	return c.JSON(viewmodel.NewMyIPResponse(result))
}
