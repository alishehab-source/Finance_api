package routes

import (
    "finance-api/handlers"
    "finance-api/middleware"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
    api := app.Group("/api")
    
    // Auth routes
    auth := api.Group("/auth")
    auth.Post("/register", handlers.Register)
    auth.Post("/login", handlers.Login)
    
    // Protected routes
    protected := api.Group("", middleware.AuthMiddleware())
    
    // Expense routes
    expenses := protected.Group("/expenses")
    expenses.Get("/", handlers.GetExpenses)
    expenses.Post("/", handlers.CreateExpense)
    expenses.Get("/stats", handlers.GetExpenseStats)
    expenses.Put("/:id", handlers.UpdateExpense)
    expenses.Delete("/:id", handlers.DeleteExpense)
    
    // Category routes
    categories := protected.Group("/categories")
    categories.Get("/", handlers.GetCategories)
    categories.Post("/", handlers.CreateCategory)
    categories.Put("/:id", handlers.UpdateCategory)
    categories.Delete("/:id", handlers.DeleteCategory)
}