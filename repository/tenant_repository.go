package repository

import (
	"errors"
	"fmt"
	"time"

	"influxql-proxy/config"
	"influxql-proxy/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type TenantRepositoryInterface interface {
	GetByAPIKey(apiKey string) (*models.Tenant, error)
	GetByID(tenantID string) (*models.Tenant, error)
	GetRetentionPolicies(tenantID string) ([]models.RetentionPolicy, error)
}

type TenantRepository struct {
	db *gorm.DB
}

func NewTenantRepository(cfg *config.Config) (*TenantRepository, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.PostgresHost,
		cfg.PostgresPort,
		cfg.PostgresUser,
		cfg.PostgresPassword,
		cfg.PostgresDB,
		cfg.PostgresSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &TenantRepository{db: db}, nil
}

func (r *TenantRepository) GetByAPIKey(apiKey string) (*models.Tenant, error) {
	var tenant models.Tenant
	result := r.db.Where("api_key = ? AND is_active = ?", apiKey, true).First(&tenant)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("tenant not found for API key")
		}
		return nil, result.Error
	}
	return &tenant, nil
}

func (r *TenantRepository) GetByID(tenantID string) (*models.Tenant, error) {
	var tenant models.Tenant
	result := r.db.Where("id = ?", tenantID).First(&tenant)
	if result.Error != nil {
		return nil, result.Error
	}
	return &tenant, nil
}

func (r *TenantRepository) GetRetentionPolicies(tenantID string) ([]models.RetentionPolicy, error) {
	var policies []models.RetentionPolicy
	result := r.db.Where("tenant_id = ?", tenantID).Find(&policies)
	if result.Error != nil {
		return nil, result.Error
	}
	return policies, nil
}

func (r *TenantRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&models.Tenant{}, &models.RetentionPolicy{})
}

func (r *TenantRepository) DB() *gorm.DB {
	return r.db
}

type MockTenantRepository struct {
	tenants map[string]*models.Tenant
}

func NewMockTenantRepository() *MockTenantRepository {
	now := time.Now()
	return &MockTenantRepository{
		tenants: map[string]*models.Tenant{
			"demo-key-12345": {
				ID:          "tenant-001",
				Name:        "Demo Tenant 1",
				APIKey:      "demo-key-12345",
				Description: "Demo tenant for testing purposes",
				CreatedAt:   now,
				UpdatedAt:   now,
				IsActive:    true,
			},
			"demo-key-67890": {
				ID:          "tenant-002",
				Name:        "Demo Tenant 2",
				APIKey:      "demo-key-67890",
				Description: "Another demo tenant",
				CreatedAt:   now,
				UpdatedAt:   now,
				IsActive:    true,
			},
		},
	}
}

func (m *MockTenantRepository) GetByAPIKey(apiKey string) (*models.Tenant, error) {
	tenant, exists := m.tenants[apiKey]
	if !exists {
		return nil, fmt.Errorf("tenant not found for API key")
	}
	return tenant, nil
}

func (m *MockTenantRepository) GetByID(tenantID string) (*models.Tenant, error) {
	for _, tenant := range m.tenants {
		if tenant.ID == tenantID {
			return tenant, nil
		}
	}
	return nil, fmt.Errorf("tenant not found")
}

func (m *MockTenantRepository) GetRetentionPolicies(tenantID string) ([]models.RetentionPolicy, error) {
	now := time.Now()
	return []models.RetentionPolicy{
		{
			ID:          "rp-001",
			TenantID:    tenantID,
			Name:        "30_days",
			Duration:    "30d",
			Description: "30 days retention policy",
			CreatedAt:   now,
			UpdatedAt:   now,
			IsDefault:   true,
		},
	}, nil
}
