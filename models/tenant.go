package models

import (
	"time"
)

type Tenant struct {
	ID          string    `gorm:"primaryKey;column:id;type:varchar(64)"`
	Name        string    `gorm:"column:name;type:varchar(128);not null"`
	APIKey      string    `gorm:"column:api_key;type:varchar(64);uniqueIndex;not null"`
	Description string    `gorm:"column:description;type:text"`
	CreatedAt   time.Time `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null"`
	IsActive    bool      `gorm:"column:is_active;default:true"`
}

func (Tenant) TableName() string {
	return "tenants"
}

type RetentionPolicy struct {
	ID          string    `gorm:"primaryKey;column:id;type:varchar(64)"`
	TenantID    string    `gorm:"column:tenant_id;type:varchar(64);index;not null"`
	Name        string    `gorm:"column:name;type:varchar(128);not null"`
	Duration    string    `gorm:"column:duration;type:varchar(32);not null"`
	Description string    `gorm:"column:description;type:text"`
	CreatedAt   time.Time `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null"`
	IsDefault   bool      `gorm:"column:is_default;default:false"`
}

func (RetentionPolicy) TableName() string {
	return "retention_policies"
}
