package handlers

import "github.com/gofiber/fiber/v3"

type VehiclesHandler struct {
}

func NewVehiclesHandler() *VehiclesHandler {
	return &VehiclesHandler{}
}

func (h *VehiclesHandler) GetAllVehicles(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"vehicles": []string{"Vehicle 1", "Vehicle 2", "Vehicle 3"}})
}
