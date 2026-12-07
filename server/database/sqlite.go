package database

import (
	"log"

	"github.com/lockland/cantina-charis/server/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var Conn *gorm.DB
var err error

func Connect(url string) {
	// FullSaveAssociations: true — pedidos devem usar saveOrderRowTx; senão Save(order) zera credit_balance após troco.
	Conn, err = gorm.Open(sqlite.Open(url), &gorm.Config{
		Logger:               logger.Default.LogMode(logger.Info),
		FullSaveAssociations: true,
	})
	if err != nil {
		panic("failed to connect database")
	}

	Conn.Exec("PRAGMA foreign_keys = ON;")

	err = Conn.AutoMigrate(
		new(models.Event),
		new(models.Outgoing),
		new(models.Customer),
		new(models.Product),
		new(models.Order),
		new(models.OrderProduct),
	)
	if err != nil {
		log.Printf("AutoMigrate: %v", err)
	}
	ensureCustomerCreditBalanceColumn(Conn)

	Conn.SetupJoinTable(new(models.Order), "Products", new(models.OrderProduct))
	Conn.SetupJoinTable(new(models.Product), "Orders", new(models.OrderProduct))
}
