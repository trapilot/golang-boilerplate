package repository

import (
	"context"
	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
	"time"
)

// MemberRepository defines the interface for member data operations
type MemberRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, member *entity.Member) error
	GetByID(ctx context.Context, id int) (*entity.Member, error)
	GetByEmail(ctx context.Context, email string) (*entity.Member, error)
	GetByPhone(ctx context.Context, phone string) (*entity.Member, error)
	GetByCode(ctx context.Context, code string) (*entity.Member, error)
	Update(ctx context.Context, member *entity.Member) error
	Delete(ctx context.Context, id int) error

	// Query operations
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Member, error)
	Count(ctx context.Context, conditions map[string]interface{}) (int64, error)
	Exists(ctx context.Context, conditions map[string]interface{}) (bool, error)

	// Member-specific operations
	GetActiveMembers(ctx context.Context, limit, offset int) ([]*entity.Member, error)
	GetMembersByTier(ctx context.Context, tierID int) ([]*entity.Member, error)
	UpdatePoints(ctx context.Context, memberID int, points int) error
	UpdateTier(ctx context.Context, memberID int, tierID int) error
	GetMembersByBirthMonth(ctx context.Context, month int) ([]*entity.Member, error)
}

// TierRepository defines the interface for tier data operations
type TierRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, tier *entity.Tier) error
	GetByID(ctx context.Context, id int) (*entity.Tier, error)
	GetByCode(ctx context.Context, code string) (*entity.Tier, error)
	Update(ctx context.Context, tier *entity.Tier) error
	Delete(ctx context.Context, id int) error

	// Query operations
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Tier, error)
	Count(ctx context.Context, conditions map[string]interface{}) (int64, error)

	// Tier-specific operations
	GetActiveTiers(ctx context.Context) ([]*entity.Tier, error)
	GetTierByPoints(ctx context.Context, points int) (*entity.Tier, error)
	GetTierHierarchy(ctx context.Context) ([]*entity.Tier, error)
}

// TierLanguageRepository defines the interface for tier language operations
type TierLanguageRepository interface {
	Create(ctx context.Context, tierLang *entity.TierLanguage) error
	GetByTierAndLanguage(ctx context.Context, tierID int, language string) (*entity.TierLanguage, error)
	GetByTierID(ctx context.Context, tierID int) ([]*entity.TierLanguage, error)
	Update(ctx context.Context, tierLang *entity.TierLanguage) error
	Delete(ctx context.Context, tierID int, language string) error
}

// MemberPointHistoryRepository defines the interface for member point history operations
type MemberPointHistoryRepository interface {
	Create(ctx context.Context, pointHistory *entity.MemberPointHistory) error
	GetByMemberID(ctx context.Context, memberID int, limit, offset int) ([]*entity.MemberPointHistory, error)
	GetPointBalance(ctx context.Context, memberID int) (int, error)
	GetEarnedPoints(ctx context.Context, memberID int, from, to *time.Time) (int, error)
	GetRedeemedPoints(ctx context.Context, memberID int, from, to *time.Time) (int, error)
	GetExpiredPoints(ctx context.Context, memberID int) (int, error)
	ExpirePoints(ctx context.Context, memberID int) error
}

// MemberTierHistoryRepository defines the interface for member tier history operations
type MemberTierHistoryRepository interface {
	Create(ctx context.Context, tierHistory *entity.MemberTierHistory) error
	GetByMemberID(ctx context.Context, memberID int) ([]*entity.MemberTierHistory, error)
	GetCurrentTier(ctx context.Context, memberID int) (*entity.MemberTierHistory, error)
}

// MemberTokenHistoryRepository defines the interface for member token history operations
type MemberTokenHistoryRepository interface {
	Create(ctx context.Context, tokenHistory *entity.MemberTokenHistory) error
	GetByMemberID(ctx context.Context, memberID int) ([]*entity.MemberTokenHistory, error)
	GetActiveTokens(ctx context.Context, memberID int) ([]*entity.MemberTokenHistory, error)
	DeactivateToken(ctx context.Context, memberToken string) error
	DeactivateAllMemberTokens(ctx context.Context, memberID int) error
	CleanupExpiredTokens(ctx context.Context) error
}

// MemberDeviceHistoryRepository defines the interface for member device history operations
type MemberDeviceHistoryRepository interface {
	Create(ctx context.Context, deviceHistory *entity.MemberDeviceHistory) error
	GetByMemberID(ctx context.Context, memberID int) ([]*entity.MemberDeviceHistory, error)
	GetActiveDevices(ctx context.Context, memberID int) ([]*entity.MemberDeviceHistory, error)
	UpdateDeviceToken(ctx context.Context, deviceID, newToken string) error
	DeactivateDevice(ctx context.Context, deviceID string) error
}

// MemberVerifyHistoryRepository defines the interface for member verification history operations
type MemberVerifyHistoryRepository interface {
	Create(ctx context.Context, verifyHistory *entity.MemberVerifyHistory) error
	GetByCode(ctx context.Context, code string) (*entity.MemberVerifyHistory, error)
	GetActiveVerification(ctx context.Context, memberID int, channel, verifyType string) (*entity.MemberVerifyHistory, error)
	MarkAsVerified(ctx context.Context, code string) error
	IncrementAttempts(ctx context.Context, code string) error
	ExpireVerification(ctx context.Context, code string) error
	CleanupExpiredVerifications(ctx context.Context) error
}

// MemberNotifyHistoryRepository defines the interface for member notification history operations
type MemberNotifyHistoryRepository interface {
	Create(ctx context.Context, notifyHistory *entity.MemberNotifyHistory) error
	GetByMemberID(ctx context.Context, memberID int, limit, offset int) ([]*entity.MemberNotifyHistory, error)
	GetUnreadNotifications(ctx context.Context, memberID int) ([]*entity.MemberNotifyHistory, error)
	MarkAsRead(ctx context.Context, id int) error
	MarkAllAsRead(ctx context.Context, memberID int) error
	GetNotificationStats(ctx context.Context, memberID int) (total, unread int, err error)
}

// MemberProductHistoryRepository defines the interface for member product history operations
type MemberProductHistoryRepository interface {
	Create(ctx context.Context, productHistory *entity.MemberProductHistory) error
	GetByMemberID(ctx context.Context, memberID int, action string, limit, offset int) ([]*entity.MemberProductHistory, error)
	GetProductViews(ctx context.Context, productID int, from, to *time.Time) (int64, error)
	GetMemberProductInteractions(ctx context.Context, memberID, productID int) ([]*entity.MemberProductHistory, error)
	GetPopularProducts(ctx context.Context, action string, limit int) ([]int, error)
}
