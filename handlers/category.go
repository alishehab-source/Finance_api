package handlers

import (
    "finance-api/config"
    "finance-api/models"
    "github.com/gofiber/fiber/v2"
)

type CreateCategoryRequest struct {
    Name string `json:"name"`
    Icon string `json:"icon"`
}

func GetCategories(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    
    var categories []models.Category
    if err := config.DB.Where("user_id = ?", userID).Find(&categories).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to fetch categories",
        })
    }
    
    return c.JSON(fiber.Map{
        "categories": categories,
    })
}

func CreateCategory(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    req := new(CreateCategoryRequest)
    
    if err := c.BodyParser(req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }
    
    category := models.Category{
        Name:   req.Name,
        Icon:   req.Icon,
        UserID: userID,
    }
    
    if err := config.DB.Create(&category).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to create category",
        })
    }
    
    return c.Status(fiber.StatusCreated).JSON(fiber.Map{
        "message":  "Category created successfully",
        "category": category,
    })
}

func UpdateCategory(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    categoryID := c.Params("id")
    
    var category models.Category
    if err := config.DB.Where("id = ? AND user_id = ?", categoryID, userID).First(&category).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Category not found",
        })
    }
    
    req := new(CreateCategoryRequest)
    if err := c.BodyParser(req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }
    
    category.Name = req.Name
    category.Icon = req.Icon
    
    if err := config.DB.Save(&category).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to update category",
        })
    }
    
    return c.JSON(fiber.Map{
        "message":  "Category updated successfully",
        "category": category,
    })
}

func DeleteCategory(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    categoryID := c.Params("id")
    
    // التحقق من عدم وجود مصروفات مرتبطة
    var count int64
    config.DB.Model(&models.Expense{}).Where("category_id = ? AND user_id = ?", categoryID, userID).Count(&count)
    
    if count > 0 {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Cannot delete category with existing expenses",
        })
    }
    
    result := config.DB.Where("id = ? AND user_id = ?", categoryID, userID).Delete(&models.Category{})
    
    if result.RowsAffected == 0 {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Category not found",
        })
    }
    
    return c.JSON(fiber.Map{
        "message": "Category deleted successfully",
    })
}