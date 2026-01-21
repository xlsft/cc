package routesCodeParam

import (
	"github.com/gofiber/fiber/v2"
	"github.com/xlsft/cc/internal/database"
	"github.com/xlsft/cc/internal/database/models"
	"github.com/xlsft/cc/internal/utils"
	"gorm.io/gorm"
)

func HandleGet(ctx *fiber.Ctx) error {
	code := ctx.Params("code")
	db := database.UseDb()
	var result models.Link
	err := db.Model(&models.Link{}).Where("code = ?", code).First(&result).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(utils.DefineError("Link not found"))
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(utils.DefineError(err.Error()))
	}

	go db.Model(&models.Link{}).Where("uuid = ?", result.Uuid).UpdateColumn("visits", gorm.Expr("visits + ?", 1))

	return ctx.Redirect(result.Redirect)
}
