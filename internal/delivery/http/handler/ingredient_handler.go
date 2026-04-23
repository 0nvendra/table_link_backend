package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	ingredientUC "github.com/tablelink/backend/internal/usecase/ingredient"
)

type IngredientHandler struct {
	uc ingredientUC.IngredientUseCase
}

func NewIngredientHandler(uc ingredientUC.IngredientUseCase) *IngredientHandler {
	return &IngredientHandler{uc: uc}
}

func (h *IngredientHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	items, total, err := h.uc.GetAll(c.Context(), page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"data":  items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *IngredientHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	ing, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "ingredient not found"})
	}
	return c.JSON(fiber.Map{"data": ing})
}

func (h *IngredientHandler) Create(c *fiber.Ctx) error {
	var req ingredientUC.CreateIngredientRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}

	ing, err := h.uc.Create(c.Context(), &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": ing, "message": "ingredient created"})
}

func (h *IngredientHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req ingredientUC.UpdateIngredientRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}

	ing, err := h.uc.Update(c.Context(), id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"data": ing, "message": "ingredient updated"})
}

func (h *IngredientHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "ingredient deleted"})
}
