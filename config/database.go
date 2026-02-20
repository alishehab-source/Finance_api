package config

import (
    "finance-api/models"
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "log"
)

var DB *gorm.DB  

func ConnectDatabase() {
    var err error
    
   
    DB, err = gorm.Open(sqlite.Open("database.db"), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
    })
    
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    
    log.Println("Database connected!")
    
    
    err = DB.AutoMigrate(
        &models.User{},
        &models.Category{},
        &models.Expense{},
    )
    
    if err != nil {
        log.Fatal("Failed to migrate:", err)
    }
    
    log.Println(" Database migrated!")
}