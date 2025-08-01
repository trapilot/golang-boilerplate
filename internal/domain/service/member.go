package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/auth"
	"go-web-app/pkg/cache"
	"go-web-app/pkg/database"
	"go-web-app/pkg/repository"
	"go-web-app/pkg/utils"
)

var (
	ErrMemberNotFound           = errors.New("member not found")
	ErrMemberAlreadyExists      = errors.New("member already exists")
	ErrMemberInvalidCredentials = errors.New("invalid credentials")
	ErrMemberInactive           = errors.New("member is inactive")
	ErrMemberDeleted            = errors.New("member is deleted")
	ErrTierNotFound             = errors.New("tier not found")
	ErrInsufficientPoints       = errors.New("insufficient points")
	ErrPointsExpired            = errors.New("points expired")
	ErrInvalidPointTransaction  = errors.New("invalid point transaction")
)

// MemberService provides business logic for member operations
type MemberService struct {
	tierRepo               *repository.BaseRepository[entity.Tier]
	memberRepo             *repository.BaseRepository[entity.Member]
	memberPointRepo        *repository.BaseRepository[entity.MemberPointHistory]
	memberTierRepo         *repository.BaseRepository[entity.MemberTierHistory]
	memberTokenRepo        *repository.BaseRepository[entity.MemberTokenHistory]
	memberProductRepo      *repository.BaseRepository[entity.MemberProductHistory]
	memberNotificationRepo *repository.BaseRepository[entity.MemberNotifyHistory]
	memberVerificationRepo *repository.BaseRepository[entity.MemberVerifyHistory]
	deviceHistoryRepo      *repository.BaseRepository[entity.Member]
	authService            auth.Service
	maxPasswordAttempts    int
	pointExpiryDays        int
}

// NewMemberService creates a new member service instance
func NewMemberService(
	db database.Client,
	cache cache.Cache,
	authService auth.Service,
) *MemberService {
	return &MemberService{
		tierRepo:               repository.NewBaseRepository[entity.Tier](db, "tiers", "id"),
		memberRepo:             repository.NewBaseRepository[entity.Member](db, "members", "id"),
		memberPointRepo:        repository.NewBaseRepository[entity.MemberPointHistory](db, "member_point_histories", "id"),
		memberTierRepo:         repository.NewBaseRepository[entity.MemberTierHistory](db, "member_tier_histories", "id"),
		memberTokenRepo:        repository.NewBaseRepository[entity.MemberTokenHistory](db, "member_token_histories", "id"),
		memberProductRepo:      repository.NewBaseRepository[entity.MemberProductHistory](db, "member_product_histories", "id"),
		memberNotificationRepo: repository.NewBaseRepository[entity.MemberNotifyHistory](db, "member_notify_histories", "id"),
		memberVerificationRepo: repository.NewBaseRepository[entity.MemberVerifyHistory](db, "member_verify_histories", "id"),
		deviceHistoryRepo:      repository.NewBaseRepository[entity.Member](db, "member_device_histories", "id"),
		authService:            authService,
		maxPasswordAttempts:    5,
		pointExpiryDays:        365,
	}
}

// FindByIdentifier find a member with identifier
func (s *MemberService) FindByIdentifier(ctx context.Context, identifier string) (*entity.Member, error) {
	if utils.IsEmail(identifier) {
		return s.memberRepo.GetByField(ctx, "email", identifier)
	}
	return s.memberRepo.GetByField(ctx, "phone", identifier)
}

// CreateMember creates a new member with validation
func (s *MemberService) CreateMember(ctx context.Context, member *entity.Member) error {
	// Validate required fields
	if member.Email == nil && member.Phone == nil {
		return errors.New("either email or phone is required")
	}

	// Check if member already exists
	if member.Email != nil {
		existing, _ := s.memberRepo.GetByField(ctx, "email", *member.Email)
		if existing != nil {
			return ErrMemberAlreadyExists
		}
	}

	if member.Phone != nil {
		existing, _ := s.memberRepo.GetByField(ctx, "phone", *member.Phone)
		if existing != nil {
			return ErrMemberAlreadyExists
		}
	}

	// Generate member code if not provided
	if member.Code == nil {
		code := s.generateMemberCode()
		member.Code = &code
	}

	// Hash password
	if member.Password != "" {
		hashedPassword, err := s.authService.HashPassword(member.Password)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}
		member.Password = hashedPassword
	}

	// Set default values
	now := time.Now()
	member.CreatedAt = &now
	member.UpdatedAt = &now
	if member.IsActive == nil {
		active := true
		member.IsActive = &active
	}
	if member.IsDeleted == nil {
		deleted := false
		member.IsDeleted = &deleted
	}

	// Set default tier (lowest tier)
	if member.TierID == nil {
		tiers, err := s.tierRepo.FindAll(ctx, &repository.QueryOptions{
			Filters: []repository.Filter{
				{Field: "is_active", Operator: "=", Value: true},
			},
		})
		if err == nil && len(tiers) > 0 {
			member.TierID = &tiers[0].ID
		}
	}

	// Set initial points
	if member.Point == nil {
		points := 0
		member.Point = &points
	}
	if member.PointLifetime == nil {
		member.PointLifetime = member.Point
	}

	err := s.memberRepo.Create(ctx, member)
	if err != nil {
		return err
	}

	// Record tier assignment
	if member.TierID != nil {
		s.memberTierRepo.Create(ctx, &entity.MemberTierHistory{
			MemberID:  member.ID,
			ToTierID:  *member.TierID,
			Point:     member.Point,
			Reason:    utils.StringPtr("Initial tier assignment"),
			CreatedAt: &now,
		})
	}

	return nil
}

// AuthenticateMember authenticates a member with email/phone and password
func (s *MemberService) AuthenticateMember(ctx context.Context, identifier, password string) (*entity.Member, string, error) {
	var member *entity.Member
	var err error

	// Try to find member by email or phone
	member, err = s.FindByIdentifier(ctx, identifier)

	if err != nil || member == nil {
		return nil, "", ErrMemberNotFound
	}

	// Check if member is active
	if member.IsActive != nil && !*member.IsActive {
		return nil, "", ErrMemberInactive
	}

	if member.IsDeleted != nil && *member.IsDeleted {
		return nil, "", ErrMemberDeleted
	}

	// Check password attempts
	if member.PasswordAttempt != nil && *member.PasswordAttempt >= s.maxPasswordAttempts {
		return nil, "", errors.New("too many password attempts")
	}

	// Verify password
	if !s.authService.VerifyPassword(password, member.Password) {
		// Increment password attempt
		if member.PasswordAttempt == nil {
			member.PasswordAttempt = utils.IntPtr(1)
		} else {
			*member.PasswordAttempt++
		}
		s.memberRepo.Update(ctx, member.ID, member)
		return nil, "", ErrMemberInvalidCredentials
	}

	// Reset password attempts on successful login
	member.PasswordAttempt = utils.IntPtr(0)
	now := time.Now()
	member.LoginDate = &now
	s.memberRepo.Update(ctx, member.ID, member)

	// Generate token
	token, err := s.authService.GenerateToken(member.ID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	// Save token history
	s.memberTokenRepo.Create(ctx, &entity.MemberTokenHistory{
		MemberID:     member.ID,
		MemberToken:  token,
		RefreshToken: utils.GenerateRandomString(32),
		IsActive:     utils.BoolPtr(true),
		CreatedAt:    &now,
	})

	return member, token, nil
}

// AddPoints adds points to a member's account
func (s *MemberService) AddPoints(ctx context.Context, memberID int, points int, source, description string) error {
	if points <= 0 {
		return ErrInvalidPointTransaction
	}

	member, err := s.memberRepo.GetByID(ctx, memberID)
	if err != nil || member == nil {
		return ErrMemberNotFound
	}

	// Calculate new point balance
	currentPoints := 0
	if member.Point != nil {
		currentPoints = *member.Point
	}
	newPoints := currentPoints + points

	// Update member points
	member.Point = &newPoints
	if member.PointLifetime == nil {
		member.PointLifetime = &points
	} else {
		*member.PointLifetime += points
	}

	now := time.Now()
	member.UpdatedAt = &now

	err = s.memberRepo.Update(ctx, member.ID, member)
	if err != nil {
		return err
	}

	// Record point history
	s.memberPointRepo.Create(ctx, &entity.MemberPointHistory{
		MemberID:    memberID,
		Type:        "EARN",
		Source:      &source,
		Point:       points,
		PointBefore: &currentPoints,
		PointAfter:  &newPoints,
		Description: &description,
		ExpiresAt:   utils.TimePtr(time.Now().AddDate(0, 0, s.pointExpiryDays)),
		CreatedAt:   &now,
	})

	return nil
}

// RedeemPoints redeems points from a member's account
func (s *MemberService) RedeemPoints(ctx context.Context, memberID int, points int, source, description string) error {
	if points <= 0 {
		return ErrInvalidPointTransaction
	}

	member, err := s.memberRepo.GetByID(ctx, memberID)
	if err != nil || member == nil {
		return ErrMemberNotFound
	}

	// Check if member has enough points
	currentPoints := 0
	if member.Point != nil {
		currentPoints = *member.Point
	}

	if currentPoints < points {
		return ErrInsufficientPoints
	}

	// Calculate new point balance
	newPoints := currentPoints - points

	// Update member points
	member.Point = &newPoints
	now := time.Now()
	member.UpdatedAt = &now

	err = s.memberRepo.Update(ctx, member.ID, member)
	if err != nil {
		return err
	}

	// Record point history
	s.memberPointRepo.Create(ctx, &entity.MemberPointHistory{
		MemberID:    memberID,
		Type:        "REDEEM",
		Source:      &source,
		Point:       -points,
		PointBefore: &currentPoints,
		PointAfter:  &newPoints,
		Description: &description,
		CreatedAt:   &now,
	})

	return nil
}

// GetMemberByID retrieves a member by ID
func (s *MemberService) GetMemberByID(ctx context.Context, id int) (*entity.Member, error) {
	member, err := s.memberRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, ErrMemberNotFound
	}
	return member, nil
}

// UpdateMember updates member information
func (s *MemberService) UpdateMember(ctx context.Context, member *entity.Member) error {
	existing, err := s.memberRepo.GetByID(ctx, member.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrMemberNotFound
	}

	// Update timestamp
	now := time.Now()
	member.UpdatedAt = &now

	return s.memberRepo.Update(ctx, member.ID, member)
}

// generateMemberCode generates a unique member code
func (s *MemberService) generateMemberCode() string {
	return fmt.Sprintf("M%d%s", time.Now().Unix(), utils.GenerateRandomString(4))
}

// RecordProductInteraction records member product interaction
func (s *MemberService) RecordProductInteraction(ctx context.Context, memberID, productID int, action string, data *string) error {
	return s.memberProductRepo.Create(ctx, &entity.MemberProductHistory{
		MemberID:  memberID,
		ProductID: productID,
		Action:    action,
		Data:      data,
		CreatedAt: utils.TimePtr(time.Now()),
	})
}

// GetMemberNotifications retrieves member notifications
func (s *MemberService) GetMemberNotifications(ctx context.Context, memberID int, page, pageSize int) ([]*entity.MemberNotifyHistory, error) {
	return s.memberNotificationRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("member_id", memberID),
		},
		Pagination: &repository.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
	})
}

// MarkNotificationAsRead marks a notification as read
func (s *MemberService) MarkNotificationAsRead(ctx context.Context, notificationID int) error {
	notification, err := s.memberNotificationRepo.GetByID(ctx, notificationID)
	if err != nil || notification == nil {
		return ErrNotificationNotFound
	}

	notification.IsRead = utils.BoolPtr(true)
	return s.memberNotificationRepo.Update(ctx, notificationID, notification)
}

// CreateVerificationCode creates a verification code for member
func (s *MemberService) CreateVerificationCode(ctx context.Context, memberID int, channel, verifyType string) (string, error) {
	code := utils.GenerateRandomString(6)

	err := s.memberVerificationRepo.Create(ctx, &entity.MemberVerifyHistory{
		Channel:   channel,
		Type:      verifyType,
		Code:      code,
		MemberID:  &memberID,
		IsActive:  utils.BoolPtr(true),
		IsExpired: false,
		ExpiresAt: utils.TimePtr(time.Now().Add(15 * time.Minute)),
		CreatedAt: utils.TimePtr(time.Now()),
	})
	if err != nil {
		return "", err
	}

	return code, nil
}

// VerifyCode verifies a verification code
func (s *MemberService) VerifyCode(ctx context.Context, code string) error {
	verification, err := s.memberVerificationRepo.GetByField(ctx, "code", code)
	if err != nil || verification == nil {
		return errors.New("invalid verification code")
	}

	if verification.IsExpired || (verification.ExpiresAt != nil && verification.ExpiresAt.Before(time.Now())) {
		return errors.New("verification code expired")
	}

	if verification.IsVerified != nil && *verification.IsVerified {
		return errors.New("verification code already used")
	}

	verification.IsVerified = utils.BoolPtr(true)
	return s.memberVerificationRepo.Update(ctx, verification.ID, verification)
}
