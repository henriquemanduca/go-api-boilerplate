package model

// Item is a sample entity that demonstrates the generic CRUD stack
// (repository -> usecase -> handler). Duplicate this file plus its
// counterparts in api/dto, usecase/dto, domain/repository, usecase,
// api/handler and api/router to add a new resource.
type Item struct {
	BaseModel
	Name        string `gorm:"size:100;type:string;not null"`
	Description string `gorm:"size:500;type:string;null"`
	Enabled     bool   `gorm:"default:true"`
}
