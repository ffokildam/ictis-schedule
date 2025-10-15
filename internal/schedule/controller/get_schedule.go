package controller

import (
	"context"
	"github.com/ffokildam/ictis-schedule/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/mailru/easyjson"
)

func (c *ScheduleController) GetSchedule(ctx *fiber.Ctx) error {
	var req models.GetScheduleRequest

	if err := easyjson.Unmarshal(ctx.Body(), &req); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	schedule, err := c.Service.GetSchedule(context.Background(), req.Week, req.GroupName)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	data, err := easyjson.Marshal(schedule)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return ctx.Status(fiber.StatusOK).Send(data)
}
