package seed

import (
	"go-clean-api-boilerplate/constant"
	models "go-clean-api-boilerplate/domain/model"

	"gorm.io/gorm"
)

// Run inserts non-sensitive development data. It is safe to execute more than
// once and deliberately does not create an administrator account.
func Run(database *gorm.DB) error {
	return database.Transaction(func(tx *gorm.DB) error {
		roles := []models.Role{
			{Name: constant.AdminRoleName},
			{Name: constant.DefaultRoleName},
		}
		for i := range roles {
			if err := tx.Where("name = ?", roles[i].Name).FirstOrCreate(&roles[i]).Error; err != nil {
				return err
			}
		}

		item := models.Item{
			Name:        "Sample item",
			Description: "Created by the seed command",
			Enabled:     true,
		}
		return tx.Where("name = ?", item.Name).FirstOrCreate(&item).Error
	})
}
