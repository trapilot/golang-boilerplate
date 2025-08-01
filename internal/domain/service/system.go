package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
	"go-web-app/pkg/utils"
)

var (
	ErrSettingNotFound    = errors.New("setting not found")
	ErrMediaNotFound      = errors.New("media not found")
	ErrApiKeyNotFound     = errors.New("API key not found")
	ErrApiVersionNotFound = errors.New("API version not found")
	ErrCountryNotFound    = errors.New("country not found")
	ErrDistrictNotFound   = errors.New("district not found")
	ErrInvalidApiKey      = errors.New("invalid API key")
	ErrApiKeyExpired      = errors.New("API key expired")
	ErrInvalidFileType    = errors.New("invalid file type")
	ErrFileSizeExceeded   = errors.New("file size exceeded")
)

// SystemService provides business logic for system operations
type SystemService struct {
	settingRepo      repository.BaseRepository[entity.Setting]
	mediaRepo        repository.BaseRepository[entity.Media]
	apiKeyRepo       repository.BaseRepository[entity.ApiKey]
	apiVersionRepo   repository.BaseRepository[entity.ApiVersion]
	countryRepo      repository.BaseRepository[entity.Country]
	districtRepo     repository.BaseRepository[entity.District]
	factRepo         repository.BaseRepository[entity.Fact]
	slipCounterRepo  repository.BaseRepository[entity.SlipCounter]
	auditHttpRepo    repository.BaseRepository[entity.AuditLogHttp]
	auditMysqlRepo   repository.BaseRepository[entity.AuditLogMysql]
	maxFileSize      int64
	allowedFileTypes []string
}

// NewSystemService creates a new system service instance
func NewSystemService(
	settingRepo repository.BaseRepository[entity.Setting],
	mediaRepo repository.BaseRepository[entity.Media],
	apiKeyRepo repository.BaseRepository[entity.ApiKey],
	apiVersionRepo repository.BaseRepository[entity.ApiVersion],
	countryRepo repository.BaseRepository[entity.Country],
	districtRepo repository.BaseRepository[entity.District],
	factRepo repository.BaseRepository[entity.Fact],
	slipCounterRepo repository.BaseRepository[entity.SlipCounter],
	auditHttpRepo repository.BaseRepository[entity.AuditLogHttp],
	auditMysqlRepo repository.BaseRepository[entity.AuditLogMysql],
) *SystemService {
	return &SystemService{
		settingRepo:      settingRepo,
		mediaRepo:        mediaRepo,
		apiKeyRepo:       apiKeyRepo,
		apiVersionRepo:   apiVersionRepo,
		countryRepo:      countryRepo,
		districtRepo:     districtRepo,
		factRepo:         factRepo,
		slipCounterRepo:  slipCounterRepo,
		auditHttpRepo:    auditHttpRepo,
		auditMysqlRepo:   auditMysqlRepo,
		maxFileSize:      10 * 1024 * 1024, // 10MB
		allowedFileTypes: []string{"image/jpeg", "image/png", "image/gif", "video/mp4", "application/pdf"},
	}
}

// Setting Management

// GetSetting retrieves a setting by key
func (s *SystemService) GetSetting(ctx context.Context, key string) (*entity.Setting, error) {
	setting, err := s.settingRepo.GetByField(ctx, "key", key)
	if err != nil {
		return nil, err
	}
	if setting == nil {
		return nil, ErrSettingNotFound
	}
	return setting, nil
}

// GetSettingValue retrieves a setting value by key with default fallback
func (s *SystemService) GetSettingValue(ctx context.Context, key, defaultValue string) (string, error) {
	setting, err := s.settingRepo.GetByField(ctx, "key", key)
	if err != nil {
		return defaultValue, nil
	}
	if setting == nil || setting.Value == nil {
		return defaultValue, nil
	}
	return *setting.Value, nil
}

// UpdateSetting updates or creates a setting
func (s *SystemService) UpdateSetting(ctx context.Context, key, value string) error {
	existing, _ := s.settingRepo.GetByField(ctx, "key", key)

	if existing != nil {
		existing.Value = &value
		existing.UpdatedAt = utils.TimePtr(time.Now())
		return s.settingRepo.Update(ctx, existing.ID, existing)
	}

	// Create new setting
	setting := &entity.Setting{
		Key:       key,
		Value:     &value,
		CreatedAt: utils.TimePtr(time.Now()),
		UpdatedAt: utils.TimePtr(time.Now()),
	}
	return s.settingRepo.Create(ctx, setting)
}

// GetAllSettings retrieves all settings
func (s *SystemService) GetAllSettings(ctx context.Context) ([]*entity.Setting, error) {
	return s.settingRepo.FindAll(ctx, &repository.QueryOptions{})
}

// DeleteSetting deletes a setting by key
func (s *SystemService) DeleteSetting(ctx context.Context, key string) error {
	setting, err := s.settingRepo.GetByField(ctx, "key", key)
	if err != nil {
		return err
	}
	if setting == nil {
		return ErrSettingNotFound
	}
	return s.settingRepo.Delete(ctx, setting.ID)
}

// Media Management

// UploadMedia uploads and stores media file information
func (s *SystemService) UploadMedia(ctx context.Context, media *entity.Media) error {
	// Validate file type
	if !s.isValidFileType(media.Type) {
		return ErrInvalidFileType
	}

	// Validate file size
	if media.Size != nil && *media.Size > s.maxFileSize {
		return ErrFileSizeExceeded
	}

	// Set default values
	now := time.Now()
	media.CreatedAt = &now
	media.UpdatedAt = &now
	if media.IsActive == nil {
		active := true
		media.IsActive = &active
	}

	return s.mediaRepo.Create(ctx, media)
}

// GetMediaByID retrieves media by ID
func (s *SystemService) GetMediaByID(ctx context.Context, id int) (*entity.Media, error) {
	media, err := s.mediaRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if media == nil {
		return nil, ErrMediaNotFound
	}
	return media, nil
}

// GetMediaByType retrieves media by type
func (s *SystemService) GetMediaByType(ctx context.Context, mediaType string) ([]*entity.Media, error) {
	return s.mediaRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("type", mediaType),
		},
	})
}

// DeleteMedia deletes media and its file
func (s *SystemService) DeleteMedia(ctx context.Context, id int) error {
	media, err := s.mediaRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if media == nil {
		return ErrMediaNotFound
	}

	// TODO: Delete actual file from storage

	return s.mediaRepo.Delete(ctx, id)
}

// API Key Management

// CreateApiKey creates a new API key
func (s *SystemService) CreateApiKey(ctx context.Context, apiKey *entity.ApiKey) error {
	// Generate key if not provided
	if apiKey.Key == "" {
		apiKey.Key = s.generateApiKey()
	}

	// Set default values
	now := time.Now()
	apiKey.CreatedAt = &now
	apiKey.UpdatedAt = &now
	if apiKey.IsActive == nil {
		active := true
		apiKey.IsActive = &active
	}

	return s.apiKeyRepo.Create(ctx, apiKey)
}

// ValidateApiKey validates an API key
func (s *SystemService) ValidateApiKey(ctx context.Context, key string) (*entity.ApiKey, error) {
	apiKey, err := s.apiKeyRepo.GetByField(ctx, "key", key)
	if err != nil {
		return nil, err
	}
	if apiKey == nil {
		return nil, ErrInvalidApiKey
	}

	// Check if active
	if apiKey.IsActive == nil || !*apiKey.IsActive {
		return nil, ErrInvalidApiKey
	}

	// Check expiration
	if apiKey.ExpiresAt != nil && apiKey.ExpiresAt.Before(time.Now()) {
		return nil, ErrApiKeyExpired
	}

	// Update last used
	apiKey.LastUsedAt = utils.TimePtr(time.Now())
	s.apiKeyRepo.Update(ctx, apiKey.ID, apiKey)

	return apiKey, nil
}

// RevokeApiKey revokes an API key
func (s *SystemService) RevokeApiKey(ctx context.Context, keyID int) error {
	apiKey, err := s.apiKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return err
	}
	if apiKey == nil {
		return ErrApiKeyNotFound
	}

	active := false
	apiKey.IsActive = &active
	apiKey.UpdatedAt = utils.TimePtr(time.Now())
	return s.apiKeyRepo.Update(ctx, apiKey.ID, apiKey)
}

// GetApiKeysByUser retrieves API keys for a user
func (s *SystemService) GetApiKeysByUser(ctx context.Context, userID int) ([]*entity.ApiKey, error) {
	return s.apiKeyRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("user_id", userID),
		},
	})
}

// API Version Management

// CreateApiVersion creates a new API version
func (s *SystemService) CreateApiVersion(ctx context.Context, version *entity.ApiVersion) error {
	// Validate version format
	if version.Version == "" {
		return errors.New("version is required")
	}

	// Check if version already exists
	existing, _ := s.apiVersionRepo.GetByField(ctx, "version", version.Version)
	if existing != nil {
		return errors.New("version already exists")
	}

	// Set default values
	now := time.Now()
	version.CreatedAt = &now
	version.UpdatedAt = &now
	if version.IsActive == nil {
		active := true
		version.IsActive = &active
	}

	return s.apiVersionRepo.Create(ctx, version)
}

// GetCurrentApiVersion retrieves the current active API version
func (s *SystemService) GetCurrentApiVersion(ctx context.Context) (*entity.ApiVersion, error) {
	return s.apiVersionRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("is_active", true),
		},
	})
}

// GetSupportedApiVersions retrieves all supported API versions
func (s *SystemService) GetSupportedApiVersions(ctx context.Context) ([]*entity.ApiVersion, error) {
	return s.apiVersionRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("is_deprecated", false),
		},
	})
}

// DeprecateApiVersion marks an API version as deprecated
func (s *SystemService) DeprecateApiVersion(ctx context.Context, versionID int) error {
	version, err := s.apiVersionRepo.GetByID(ctx, versionID)
	if err != nil {
		return err
	}
	if version == nil {
		return ErrApiVersionNotFound
	}

	version.IsDeprecated = utils.BoolPtr(true)
	version.UpdatedAt = utils.TimePtr(time.Now())
	return s.apiVersionRepo.Update(ctx, version.ID, version)
}

// Location Management

// GetCountries retrieves all countries
func (s *SystemService) GetCountries(ctx context.Context) ([]*entity.Country, error) {
	return s.countryRepo.FindAll(ctx, nil)
}

// GetCountryByCode retrieves a country by code
func (s *SystemService) GetCountryByCode(ctx context.Context, code string) (*entity.Country, error) {
	country, err := s.countryRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("code", code),
		},
	})
	if err != nil {
		return nil, err
	}
	if country == nil {
		return nil, ErrCountryNotFound
	}
	return country, nil
}

// GetDistrictsByCountry retrieves districts by country
func (s *SystemService) GetDistrictsByCountry(ctx context.Context, countryID int) ([]*entity.District, error) {
	return s.districtRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("country_id", countryID),
		},
	})
}

// GetDistrictByCode retrieves a district by code
func (s *SystemService) GetDistrictByCode(ctx context.Context, code string) (*entity.District, error) {
	district, err := s.districtRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("code", code),
		},
	})
	if err != nil {
		return nil, err
	}
	if district == nil {
		return nil, ErrDistrictNotFound
	}
	return district, nil
}

// Fact Management

// CreateFact creates a new fact entry
func (s *SystemService) CreateFact(ctx context.Context, fact *entity.Fact) error {
	now := time.Now()
	fact.CreatedAt = &now
	fact.UpdatedAt = &now
	return s.factRepo.Create(ctx, fact)
}

// GetFactsByDate retrieves facts by date range
func (s *SystemService) GetFactsByDate(ctx context.Context, startDate, endDate time.Time) ([]*entity.Fact, error) {
	return s.factRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Gte("created_at", startDate),
			repository.Lte("created_at", endDate),
		},
	})
}

// GetFactsByType retrieves facts by type
func (s *SystemService) GetFactsByType(ctx context.Context, factType string) ([]*entity.Fact, error) {
	return s.factRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("type", factType),
		},
	})
}

// Slip Counter Management

// GetNextSlipNumber generates the next slip number for a given type
func (s *SystemService) GetNextSlipNumber(ctx context.Context, slipType string) (string, error) {
	counter, err := s.slipCounterRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("type", slipType),
		},
	})
	if err != nil {
		return "", err
	}

	if counter == nil {
		// Create new counter
		counter = &entity.SlipCounter{
			Type:      slipType,
			Counter:   1,
			Prefix:    utils.StringPtr(s.getSlipPrefix(slipType)),
			CreatedAt: utils.TimePtr(time.Now()),
			UpdatedAt: utils.TimePtr(time.Now()),
		}
		err = s.slipCounterRepo.Create(ctx, counter)
		if err != nil {
			return "", err
		}
	} else {
		// Increment counter
		err = s.slipCounterRepo.Increment(ctx, counter.ID, map[string]int64{
			"counter": 1,
		})
		if err != nil {
			return "", err
		}
	}

	return fmt.Sprintf("%s%06d", counter.Prefix, counter.Counter), nil
}

// ResetSlipCounter resets a slip counter
func (s *SystemService) ResetSlipCounter(ctx context.Context, slipType string) error {
	counter, err := s.slipCounterRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("type", slipType),
		},
	})
	if err != nil {
		return err
	}

	counter.Counter = 0
	return s.slipCounterRepo.Update(ctx, counter.ID, counter)
}

// Audit Log Management

// LogHttpRequest logs an HTTP request
func (s *SystemService) LogHttpRequest(ctx context.Context, log *entity.AuditLogHttp) error {
	now := time.Now()
	log.CreatedAt = &now
	return s.auditHttpRepo.Create(ctx, log)
}

// Helper methods

func (s *SystemService) isValidFileType(fileType string) bool {
	for _, allowedType := range s.allowedFileTypes {
		if allowedType == fileType {
			return true
		}
	}
	return false
}

func (s *SystemService) generateApiKey() string {
	return utils.GenerateRandomString(32)
}

func (s *SystemService) getSlipPrefix(slipType string) string {
	prefixes := map[string]string{
		"INVOICE": "INV",
		"RECEIPT": "RCP",
		"ORDER":   "ORD",
		"PAYMENT": "PAY",
		"REFUND":  "REF",
		"CREDIT":  "CRD",
		"DEBIT":   "DBT",
	}

	if prefix, exists := prefixes[slipType]; exists {
		return prefix
	}
	return "DOC"
}
