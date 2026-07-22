package handlers

import (
	"context"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/mirza-simsek/net-scope/backend/api/viewmodel"
	"github.com/mirza-simsek/net-scope/backend/common/model"
	"github.com/mirza-simsek/net-scope/backend/common/service"
)

type PacketCaptureHandler struct {
	packetCaptureService service.IPacketCaptureService
}

func NewPacketCaptureHandler(packetCaptureService service.IPacketCaptureService) PacketCaptureHandler {
	return PacketCaptureHandler{packetCaptureService: packetCaptureService}
}

func (h PacketCaptureHandler) Interfaces(c *fiber.Ctx) error {
	interfaces, err := h.packetCaptureService.ListInterfaces()
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(viewmodel.NewPacketCaptureInterfacesResponse(interfaces))
}

// Capture, sorgu parametreleriyle gelen yakalama isteğini WebSocket üzerinden
// başlatır; her çözümlenen paket bağlantı üzerinden anlık olarak gönderilir.
func (h PacketCaptureHandler) Capture(conn *websocket.Conn) {
	defer conn.Close()

	maxPackets, _ := strconv.Atoi(conn.Query("maxPackets"))
	request := viewmodel.PacketCaptureRequest{
		Interface:  conn.Query("interface"),
		Filter:     conn.Query("filter"),
		MaxPackets: maxPackets,
	}

	if err := request.Validate(); err != nil {
		_ = conn.WriteJSON(viewmodel.NewPacketCaptureErrorMessage(err.Error()))
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				cancel()
				return
			}
		}
	}()

	total := 0
	writeErr := error(nil)
	err := h.packetCaptureService.Capture(ctx, request.ToServiceInput(), func(packet model.CapturedPacket) {
		if writeErr != nil {
			return
		}

		total++
		if err := conn.WriteJSON(viewmodel.NewPacketMessage(packet)); err != nil {
			writeErr = err
			cancel()
		}
	})

	if writeErr != nil {
		return
	}

	if err != nil && !errors.Is(err, context.Canceled) {
		_ = conn.WriteJSON(viewmodel.NewPacketCaptureErrorMessage(err.Error()))
		return
	}

	_ = conn.WriteJSON(viewmodel.NewPacketCaptureDoneMessage(total))
}
