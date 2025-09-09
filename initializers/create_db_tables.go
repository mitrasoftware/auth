package initializers

import "shool/auth/models"

func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
}
