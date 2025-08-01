package repository

import (
	"context"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
)

// SettingRepository defines the interface for system setting data operations
type SettingRepository interface {
	Create(ctx context.Context, setting *entity.Setting) error
	GetByID(ctx context.Context, id int) (*entity.Setting, error)
	GetByKey(ctx context.Context, key string) (*entity.Setting, error)
	Update(ctx context.Context, setting *entity.Setting) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Setting, error)
	GetByCategory(ctx context.Context, category string) ([]*entity.Setting, error)
	GetPublicSettings(ctx context.Context) ([]*entity.Setting, error)
	GetSystemSettings(ctx context.Context) ([]*entity.Setting, error)
	BulkUpdate(ctx context.Context, settings []*entity.Setting) error
	GetSettingValue(ctx context.Context, key string) (string, error)
	SetSettingValue(ctx context.Context, key, value string) error
}

// MediaRepository defines the interface for media data operations
type MediaRepository interface {
	Create(ctx context.Context, media *entity.Media) error
	GetByID(ctx context.Context, id int) (*entity.Media, error)
	GetByPath(ctx context.Context, path string) (*entity.Media, error)
	Update(ctx context.Context, media *entity.Media) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Media, error)
	GetByType(ctx context.Context, mediaType string, options *repository.QueryOptions) ([]*entity.Media, error)
	GetByCategory(ctx context.Context, category string, options *repository.QueryOptions) ([]*entity.Media, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.Media, error)
	GetOrphanedMedia(ctx context.Context) ([]*entity.Media, error)
	GetMediaBySize(ctx context.Context, minSize, maxSize int64, options *repository.QueryOptions) ([]*entity.Media, error)
	UpdateUsageCount(ctx context.Context, mediaID int) error
	GetUnusedMedia(ctx context.Context, days int) ([]*entity.Media, error)
}

// ApiKeyRepository defines the interface for API key data operations
type ApiKeyRepository interface {
	Create(ctx context.Context, apiKey *entity.ApiKey) error
	GetByID(ctx context.Context, id int) (*entity.ApiKey, error)
	GetByKey(ctx context.Context, key string) (*entity.ApiKey, error)
	GetByName(ctx context.Context, name string) (*entity.ApiKey, error)
	Update(ctx context.Context, apiKey *entity.ApiKey) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.ApiKey, error)
	GetActiveKeys(ctx context.Context) ([]*entity.ApiKey, error)
	GetExpiredKeys(ctx context.Context) ([]*entity.ApiKey, error)
	GetKeysByType(ctx context.Context, keyType string) ([]*entity.ApiKey, error)
	ValidateKey(ctx context.Context, key string) (*entity.ApiKey, error)
	UpdateLastUsed(ctx context.Context, keyID int) error
	RevokeKey(ctx context.Context, keyID int) error
	RegenerateKey(ctx context.Context, keyID int) (string, error)
}

// ApiVersionRepository defines the interface for API version data operations
type ApiVersionRepository interface {
	Create(ctx context.Context, apiVersion *entity.ApiVersion) error
	GetByID(ctx context.Context, id int) (*entity.ApiVersion, error)
	GetByVersion(ctx context.Context, version string) (*entity.ApiVersion, error)
	Update(ctx context.Context, apiVersion *entity.ApiVersion) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.ApiVersion, error)
	GetActiveVersions(ctx context.Context) ([]*entity.ApiVersion, error)
	GetLatestVersion(ctx context.Context) (*entity.ApiVersion, error)
	GetSupportedVersions(ctx context.Context) ([]*entity.ApiVersion, error)
	DeprecateVersion(ctx context.Context, versionID int) error
	GetVersionByStatus(ctx context.Context, status string) ([]*entity.ApiVersion, error)
}

// CountryRepository defines the interface for country data operations
type CountryRepository interface {
	Create(ctx context.Context, country *entity.Country) error
	GetByID(ctx context.Context, id int) (*entity.Country, error)
	GetByCode(ctx context.Context, code string) (*entity.Country, error)
	GetByName(ctx context.Context, name string) (*entity.Country, error)
	Update(ctx context.Context, country *entity.Country) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Country, error)
	GetActiveCountries(ctx context.Context) ([]*entity.Country, error)
	GetCountriesByRegion(ctx context.Context, region string) ([]*entity.Country, error)
	Search(ctx context.Context, query string) ([]*entity.Country, error)
}

// DistrictRepository defines the interface for district data operations
type DistrictRepository interface {
	Create(ctx context.Context, district *entity.District) error
	GetByID(ctx context.Context, id int) (*entity.District, error)
	GetByCountryID(ctx context.Context, countryID int) ([]*entity.District, error)
	GetByName(ctx context.Context, name string, countryID int) (*entity.District, error)
	Update(ctx context.Context, district *entity.District) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.District, error)
	GetActiveDistricts(ctx context.Context, countryID int) ([]*entity.District, error)
	Search(ctx context.Context, query string, countryID *int) ([]*entity.District, error)
}

// FactRepository defines the interface for fact data operations
type FactRepository interface {
	Create(ctx context.Context, fact *entity.Fact) error
	GetByID(ctx context.Context, id int) (*entity.Fact, error)
	Update(ctx context.Context, fact *entity.Fact) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Fact, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.Fact, error)
	GetByType(ctx context.Context, factType string, options *repository.QueryOptions) ([]*entity.Fact, error)
	GetAggregatedData(ctx context.Context, groupBy string, startDate, endDate string) (map[string]interface{}, error)
	GetDashboardStats(ctx context.Context) (map[string]interface{}, error)
}

// SlipCounterRepository defines the interface for slip counter data operations
type SlipCounterRepository interface {
	Create(ctx context.Context, counter *entity.SlipCounter) error
	GetByID(ctx context.Context, id int) (*entity.SlipCounter, error)
	GetByType(ctx context.Context, slipType string) (*entity.SlipCounter, error)
	Update(ctx context.Context, counter *entity.SlipCounter) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.SlipCounter, error)
	IncrementCounter(ctx context.Context, slipType string) (int, error)
	GetNextNumber(ctx context.Context, slipType string) (int, error)
	ResetCounter(ctx context.Context, slipType string) error
	GetCounterValue(ctx context.Context, slipType string) (int, error)
}

// AuditLogHttpRepository defines the interface for HTTP audit log data operations
type AuditLogHttpRepository interface {
	Create(ctx context.Context, auditLog *entity.AuditLogHttp) error
	GetByID(ctx context.Context, id int) (*entity.AuditLogHttp, error)
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetByUserID(ctx context.Context, userID int, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetByMethod(ctx context.Context, method string, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetByStatusCode(ctx context.Context, statusCode int, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetByEndpoint(ctx context.Context, endpoint string, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetErrorLogs(ctx context.Context, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetSlowRequests(ctx context.Context, threshold int, options *repository.QueryOptions) ([]*entity.AuditLogHttp, error)
	GetRequestStats(ctx context.Context, startDate, endDate string) (map[string]interface{}, error)
	CleanupOldLogs(ctx context.Context, days int) error
}

// AuditLogMysqlRepository defines the interface for MySQL audit log data operations
type AuditLogMysqlRepository interface {
	Create(ctx context.Context, auditLog *entity.AuditLogMysql) error
	GetByID(ctx context.Context, id int) (*entity.AuditLogMysql, error)
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.AuditLogMysql, error)
	GetByUserID(ctx context.Context, userID int, options *repository.QueryOptions) ([]*entity.AuditLogMysql, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.AuditLogMysql, error)
	GetByOperation(ctx context.Context, operation string, options *repository.QueryOptions) ([]*entity.AuditLogMysql, error)
	GetByTable(ctx context.Context, tableName string, options *repository.QueryOptions) ([]*entity.AuditLogMysql, error)
	GetByRecordID(ctx context.Context, tableName string, recordID int, options *repository.QueryOptions) ([]*entity.AuditLogMysql, error)
	GetDatabaseStats(ctx context.Context, startDate, endDate string) (map[string]interface{}, error)
	GetTableActivity(ctx context.Context, tableName string, startDate, endDate string) (map[string]interface{}, error)
	CleanupOldLogs(ctx context.Context, days int) error
}
