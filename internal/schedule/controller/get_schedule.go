package controller

import (
	"context"
	"errors"

	"github.com/ffokildam/ictis-schedule/internal/models"
	"github.com/ffokildam/ictis-schedule/internal/schedule/service"
	"github.com/gofiber/fiber/v2"
	"github.com/mailru/easyjson"
)

func (c *ScheduleController) GetSchedule(ctx *fiber.Ctx) error {
	var req models.GetScheduleRequest

	if err := easyjson.Unmarshal(ctx.Body(), &req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.GroupName == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "group name is required",
		})
	}

	userCtx := ctx.UserContext()
	if userCtx == nil {
		userCtx = context.Background()
	}

	schedule, err := c.Service.GetSchedule(userCtx, req.Week, req.GroupName)
	if err != nil {
		if errors.Is(err, service.ErrGroupNotFound) || errors.Is(err, service.ErrWeekNotFound) {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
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
