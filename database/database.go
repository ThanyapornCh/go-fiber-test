package database

import (
	"gorm.io/gorm"
	"gorm.io/driver/postgres"
)

var (
	DBConn *gorm.DB
)

