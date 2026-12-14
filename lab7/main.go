package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Product struct {
	ID         uint
	Name       string  `gorm:"not null"`
	Price      float64 `gorm:"type:numeric(10,2);not null"`
	CategoryID uint    `gorm:"not null;index"`
}

type Category struct {
	ID       uint
	Name     string    `gorm:"not null"`
	Products []Product `gorm:"constraint:OnDelete:CASCADE;"`
}

func printCategories(db *gorm.DB, ids ...uint) {
	var categories []Category
	if err := db.Preload("Products").
		Order("id").
		Find(&categories, ids).Error; err != nil {
		log.Fatal(err)
	}
	for _, category := range categories {
		fmt.Printf("%s:\n", category.Name)
		if len(category.Products) == 0 {
			fmt.Println("  Пока нет продуктов")
		}
		for _, product := range category.Products {
			fmt.Printf("%s — %.2f ₽\n", product.Name, product.Price)
		}
	}
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("нужен DATABASE_URL")
	}
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(&Category{}, &Product{}); err != nil {
		log.Fatal(err)
	}

	electronics := Category{Name: "Электроника"}
	accessories := Category{Name: "Аксессуары"}
	if err := db.Create(&electronics).Error; err != nil {
		log.Fatal(err)
	}
	if err := db.Create(&accessories).Error; err != nil {
		log.Fatal(err)
	}

	products := []Product{
		{Name: "Микрофон", Price: 3500, CategoryID: electronics.ID},
		{Name: "Клавиатура", Price: 5000, CategoryID: electronics.ID},
	}
	if err := db.Create(&products).Error; err != nil {
		log.Fatal(err)
	}

	fmt.Println("До переноса")
	printCategories(db, electronics.ID, accessories.ID)
	if err := db.Model(&products[0]).
		Update("category_id", accessories.ID).Error; err != nil {
		log.Fatal(err)
	}

	fmt.Println("После переноса")
	printCategories(db, electronics.ID, accessories.ID)
	if err := db.Delete(&electronics).Error; err != nil {
		log.Fatal(err)
	}

	var remaining int64
	if err := db.Model(&Product{}).
		Where("category_id = ?", electronics.ID).
		Count(&remaining).Error; err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Продуктов в удалённой категории: %d\n", remaining)
	printCategories(db, accessories.ID)
}
