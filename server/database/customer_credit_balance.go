package database

import (
	"log"

	"github.com/lockland/cantina-charis/server/models"
	"gorm.io/gorm"
)

func ensureCustomerCreditBalanceColumn(db *gorm.DB) {
	if !db.Migrator().HasColumn(&models.Customer{}, "CreditBalance") {
		err := db.Migrator().AddColumn(&models.Customer{}, "CreditBalance")
		if err != nil {
			log.Printf("add customers.credit_balance: %v", err)
			return
		}
	}
	if execErr := db.Exec(`UPDATE customers SET credit_balance = '0.00' WHERE credit_balance IS NULL`).Error; execErr != nil {
		log.Printf("init customers.credit_balance: %v", execErr)
	}
}