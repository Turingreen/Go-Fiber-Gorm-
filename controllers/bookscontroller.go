package controllers

import (
	"bookie/common"
	"bookie/database"
	"bookie/helpers"
	"bookie/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetPaginateBooks(c *fiber.Ctx) error {
	books := models.Book{}

	perPage := c.Query("per_page", 10)
	sortOrder := c.Query("sort_order", "desc")
	cursor := c.Query("cursor", "")

	limit, err := strconv.ParseInt(perPage, 10, 64)
	if limit < 1 || limit > 100 {
		limit = 10
	}

	if err != nil {
		return c.Status(500).JSON("Invalid per_page option")
	}

	isFirstPage := cursor == ""
	pointsNext := false

	query := database.DB
	query, pointsNext, err = database.GetPaginatedQuery(query, pointsNext, cursor, sortOrder)
	if err != nil {
		return c.Status(500).JSON("Unable to get the paginated query")
	}

	err = query.Limit(int(limit) + 1).Find(&books).Error
	if err != nil {
		return c.Status(500).JSON("Unable to get the books data")
	}
	hasPagination := len(books) > int(limit)

	if hasPagination {
		books = books[:limit]
	}

	if !isFirstPage && !pointsNext {
		books = helpers.Reverse(books)
	}

	pageInfo := database.CalculatePagination(isFirstPage, hasPagination, int(limit), books, pointsNext)

	response := common.ResponseDTO{
		Success:    true,
		Data:       books,
		Pagination: pageInfo,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
