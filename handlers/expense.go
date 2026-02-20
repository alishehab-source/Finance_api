package handlers

import (
    "finance-api/config"
    "finance-api/models"
    "github.com/gofiber/fiber/v2"
    "time"
)

type CreateExpenseRequest struct {
    CategoryID  uint    `json:"category_id"`
    Amount      float64 `json:"amount"`
    Description string  `json:"description"`
    Date        string  `json:"date"` 
}

//  كل المصروفات 
func GetExpenses(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    
    //  للفلترة
    from := c.Query("from")           // ?from=2024-01-01
    to := c.Query("to")               // ?to=2024-12-31
    categoryID := c.Query("category") // ?category=1
    
    query := config.DB.Where("user_id = ?", userID).Preload("Category")
    
    // فلترة بالتاريخ
    if from != "" {
        fromDate, _ := time.Parse("2006-01-02", from)
        query = query.Where("date >= ?", fromDate)
    }
    
    if to != "" {
        toDate, _ := time.Parse("2006-01-02", to)
        query = query.Where("date <= ?", toDate)
    }
    
    // فلترة بالفئة
    if categoryID != "" {
        query = query.Where("category_id = ?", categoryID)
    }
    
    var expenses []models.Expense
    if err := query.Order("date DESC").Find(&expenses).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to fetch expenses",
        })
    }
    
    //  المجموع
    var total float64
    for _, expense := range expenses {
        total += expense.Amount
    }
    
    return c.JSON(fiber.Map{
        "expenses": expenses,
        "count":    len(expenses),
        "total":    total,
    })
}

// إضافة مصروف جديد
func CreateExpense(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    req := new(CreateExpenseRequest)
    
    if err := c.BodyParser(req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }
    
    // الفئة تخص المستخدم
    var category models.Category
    if err := config.DB.Where("id = ? AND user_id = ?", req.CategoryID, userID).First(&category).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Category not found",
        })
    }
    
    // تحويل التاريخ
    date, err := time.Parse("2006-01-02", req.Date)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid date format. Use YYYY-MM-DD",
        })
    }
    
    expense := models.Expense{
        UserID:      userID,
        CategoryID:  req.CategoryID,
        Amount:      req.Amount,
        Description: req.Description,
        Date:        date,
    }
    
    if err := config.DB.Create(&expense).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to create expense",
        })
    }
    
    // تحميل بيانات 
    config.DB.Preload("Category").First(&expense, expense.ID)
    
    return c.Status(fiber.StatusCreated).JSON(fiber.Map{
        "message": "Expense created successfully",
        "expense": expense,
    })
}

// تعديل مصروف
func UpdateExpense(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    expenseID := c.Params("id")
    
    var expense models.Expense
    if err := config.DB.Where("id = ? AND user_id = ?", expenseID, userID).First(&expense).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Expense not found",
        })
    }
    
    req := new(CreateExpenseRequest)
    if err := c.BodyParser(req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }
    
    date, _ := time.Parse("2006-01-02", req.Date)
    
    expense.CategoryID = req.CategoryID
    expense.Amount = req.Amount
    expense.Description = req.Description
    expense.Date = date
    
    if err := config.DB.Save(&expense).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to update expense",
        })
    }
    
    config.DB.Preload("Category").First(&expense, expense.ID)
    
    return c.JSON(fiber.Map{
        "message": "Expense updated successfully",
        "expense": expense,
    })
}

// حذف مصروف
func DeleteExpense(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    expenseID := c.Params("id")
    
    result := config.DB.Where("id = ? AND user_id = ?", expenseID, userID).Delete(&models.Expense{})
    
    if result.RowsAffected == 0 {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Expense not found",
        })
    }
    
    return c.JSON(fiber.Map{
        "message": "Expense deleted successfully",
    })
}

// إحصائيات المصروفات
func GetExpenseStats(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(uint)
    
    // إجمالي المصروفات
    var total float64
    config.DB.Model(&models.Expense{}).Where("user_id = ?", userID).Select("COALESCE(SUM(amount), 0)").Scan(&total)
    
    // عدد المصروفات
    var count int64
    config.DB.Model(&models.Expense{}).Where("user_id = ?", userID).Count(&count)
    
    // المصروفات حسب الفئة
    type CategoryStats struct {
        CategoryID   uint    `json:"category_id"`
        CategoryName string  `json:"category_name"`
        Total        float64 `json:"total"`
        Count        int64   `json:"count"`
    }
    
    var categoryStats []CategoryStats
    config.DB.Model(&models.Expense{}).
        Select("expenses.category_id, categories.name as category_name, SUM(expenses.amount) as total, COUNT(*) as count").
        Joins("JOIN categories ON categories.id = expenses.category_id").
        Where("expenses.user_id = ?", userID).
        Group("expenses.category_id, categories.name").
        Scan(&categoryStats)
    
    return c.JSON(fiber.Map{
        "total_amount":    total,
        "total_count":     count,
        "by_category":     categoryStats,
    })
}