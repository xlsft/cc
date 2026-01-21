package routesApiCreate

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/xlsft/cc/internal/database"
	"github.com/xlsft/cc/internal/database/models"
	"github.com/xlsft/cc/internal/utils"
)

func HandlePost(ctx *fiber.Ctx) error {
	request := models.LinkRequest{}
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).SendString(err.Error())
	} else if len(request.Links) == 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(utils.DefineError("No links provided"))
	} else if len(request.Links) > 1000 {
		return ctx.Status(fiber.StatusBadRequest).JSON(utils.DefineError("Too many links provided; maximum is 1000"))
	}

	requestCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if links, err := createShortLinks(requestCtx, request); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(utils.DefineError("Failed to create short links: " + err.Error()))
	} else {
		items := make([]models.LinkResponseItem, 0, len(links))
		for _, link := range links {
			items = append(items, link.LinkResponseItem)
		}

		return ctx.Status(fiber.StatusOK).JSON(models.LinkResponse{
			Links: items,
		})
	}
}

func createShortLinks(ctx context.Context, request models.LinkRequest) ([]models.Link, error) {
	db := database.UseDb()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	length := len(request.Links)
	wg := sync.WaitGroup{}
	wg.Add(length)
	links := make([]models.Link, length)
	errorChannel := make(chan error, 1)
	for i, item := range request.Links {
		result := &links[i]
		go func(item models.LinkRequestItem, result *models.Link) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			default:
			}
			if item.CustomCode != "" {
				if len(item.CustomCode) > 36 || len(item.CustomCode) == 0 || len(item.CustomCode) <= 4 {
					select {
					case errorChannel <- errors.New("Code '" + item.CustomCode + "' is invalid"):
						cancel()
					default:
					}
					return
				}
				var exists int64
				tx := db.WithContext(ctx).Model(&models.Link{}).Where("code = ?", item.CustomCode).Count(&exists)
				if tx != nil && tx.Error != nil {
					select {
					case errorChannel <- tx.Error:
						cancel()
					default:
					}
					return
				} else if exists > 0 {
					select {
					case errorChannel <- errors.New("Code '" + item.CustomCode + "' already exists"):
						cancel()
					default:
					}
					return
				} else {
					result.Code = item.CustomCode
				}
			} else {
				if generatedCode, err := utils.GenerateRandomString(6); err != nil {
					select {
					case errorChannel <- err:
						cancel()
					default:
					}
					return
				} else {
					result.Code = generatedCode
				}
			}
			if result.Code == "" {
				select {
				case errorChannel <- errors.New("Code is empty"):
					cancel()
				default:
				}
				return
			}
			result.Uuid = uuid.New().String()
			result.Redirect = item.Redirect

			tx := db.WithContext(ctx).Create(result)
			if tx != nil && tx.Error != nil {
				select {
				case errorChannel <- tx.Error:
					cancel()
				default:
				}
				return
			}
		}(item, result)
	}
	wg.Wait()
	select {
	case err := <-errorChannel:
		cancel()
		return nil, err
	default:
	}

	return links, nil
}
