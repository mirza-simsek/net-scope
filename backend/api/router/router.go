package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/mirza-simsek/net-scope/backend/api/handlers"
	"github.com/mirza-simsek/net-scope/backend/common/service"
	"github.com/mirza-simsek/net-scope/backend/pkg/app"
)

type APIRouter struct{}

func NewAPIRouter() *APIRouter {
	return &APIRouter{}
}

func (APIRouter) RegisterRoutes(a *app.App) {
	api := a.FiberApp.Group("/api")

	healthHandler := handlers.NewHealthHandler()
	portService := service.NewPortCheckService(a.Cfg.Server.PortCheckTimeout)
	portHandler := handlers.NewPortHandler(portService)
	networkScanService := service.NewNetworkScanService(
		a.Cfg.Server.NetworkScanTimeout,
		a.Cfg.Server.NetworkScanMaxHost,
		a.Cfg.Server.NetworkScanWorkers,
	)
	networkScanHandler := handlers.NewNetworkScanHandler(networkScanService)
	wakeOnLANService := service.NewWakeOnLANService()
	wakeOnLANHandler := handlers.NewWakeOnLANHandler(wakeOnLANService)
	sslService := service.NewSSLCheckService(a.Cfg.Server.SSLCheckTimeout)
	sslHandler := handlers.NewSSLHandler(sslService)
	dnsService := service.NewDNSCheckService(a.Cfg.Server.DNSCheckTimeout)
	dnsHandler := handlers.NewDNSHandler(dnsService)
	myIPService := service.NewMyIPService(a.Cfg.Server.MyIPLookupTimeout)
	myIPHandler := handlers.NewMyIPHandler(myIPService)
	packetCaptureService := service.NewPacketCaptureService(a.Cfg.Server.PacketCaptureMaxPackets)
	packetCaptureHandler := handlers.NewPacketCaptureHandler(packetCaptureService)
	packetBuilderService := service.NewPacketBuilderService()
	packetBuilderHandler := handlers.NewPacketBuilderHandler(packetBuilderService)
	whoisService := service.NewWhoisService(a.Cfg.Server.WhoisTimeout)
	whoisHandler := handlers.NewWhoisHandler(whoisService)
	mailCapturer := service.NewMailPacketCapturer(packetCaptureService)
	mailSenderService := service.NewMailSenderService(
		a.Cfg.Server.SMTPFromAddress,
		a.Cfg.Server.DNSCheckTimeout,
		mailCapturer,
	)
	mailSendHandler := handlers.NewMailSendHandler(mailSenderService)

	api.Get("/health", healthHandler.Health)
	api.Post("/ports/check", portHandler.Check)
	api.Get("/network/local", networkScanHandler.LocalNetwork)
	api.Post("/network/scan", networkScanHandler.Scan)
	api.Post("/network/wake", wakeOnLANHandler.Wake)
	api.Post("/ssl/check", sslHandler.Check)
	api.Post("/dns/check", dnsHandler.Check)
	api.Post("/whois/lookup", whoisHandler.Lookup)
	api.Get("/ip/me", myIPHandler.Me)
	api.Post("/mail/send", mailSendHandler.Send)
	api.Get("/packet-capture/interfaces", packetCaptureHandler.Interfaces)
	api.Get("/packet-builder/interfaces", packetBuilderHandler.Interfaces)
	api.Post("/packet-builder/resolve-mac", packetBuilderHandler.ResolveMac)
	api.Post("/packet-builder/build", packetBuilderHandler.Build)

	api.Use("/packet-capture/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	api.Get("/packet-capture/ws", websocket.New(packetCaptureHandler.Capture))
}
