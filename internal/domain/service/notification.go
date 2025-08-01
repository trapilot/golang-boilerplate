package service

import (
	"context"
	"errors"
	"time"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
	"go-web-app/pkg/utils"
)

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrPushNotFound         = errors.New("push notification not found")
	ErrPushGroupNotFound    = errors.New("push group not found")
	ErrMemberAlreadyInGroup = errors.New("member already in group")
	ErrInvalidPushType      = errors.New("invalid push type")
	ErrPushAlreadySent      = errors.New("push notification already sent")
	ErrGroupAlreadyExists   = errors.New("push group already exists")
	ErrMemberNotInGroup     = errors.New("member not in group")
)

// NotificationService provides business logic for notification operations
type NotificationService struct {
	notificationRepo repository.BaseRepository[entity.Notification]
	pushRepo         repository.BaseRepository[entity.Push]
	pushGroupRepo    repository.BaseRepository[entity.PushGroup]
	pushMixinRepo    repository.BaseRepository[entity.PushGroupNotificationMixins]
	pushHistoryRepo  repository.BaseRepository[entity.PushHistory]
	maxRetryAttempts int
	batchSize        int
}

// NewNotificationService creates a new notification service instance
func NewNotificationService(
	notificationRepo repository.BaseRepository[entity.Notification],
	pushRepo repository.BaseRepository[entity.Push],
	pushGroupRepo repository.BaseRepository[entity.PushGroup],
	pushMixinRepo repository.BaseRepository[entity.PushGroupNotificationMixins],
	pushHistoryRepo repository.BaseRepository[entity.PushHistory],
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		pushRepo:         pushRepo,
		pushGroupRepo:    pushGroupRepo,
		pushMixinRepo:    pushMixinRepo,
		pushHistoryRepo:  pushHistoryRepo,
		maxRetryAttempts: 3,
		batchSize:        100,
	}
}

// CreateNotification creates a new notification
func (s *NotificationService) CreateNotification(ctx context.Context, notification *entity.Notification) error {
	// Validate required fields
	if notification.Title == nil {
		return errors.New("notification title is required")
	}
	if notification.Type == nil {
		return errors.New("notification type is required")
	}

	// Set default values
	now := time.Now()
	notification.CreatedAt = &now
	notification.UpdatedAt = &now
	if notification.Status == nil {
		notification.Status = utils.StringPtr("DRAFT")
	}
	if notification.IsRead == nil {
		read := false
		notification.IsRead = &read
	}

	return s.notificationRepo.Create(ctx, notification)
}

// GetNotificationByID retrieves a notification by ID
func (s *NotificationService) GetNotificationByID(ctx context.Context, id int) (*entity.Notification, error) {
	notification, err := s.notificationRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if notification == nil {
		return nil, ErrNotificationNotFound
	}
	return notification, nil
}

// MarkNotificationAsRead marks a notification as read
func (s *NotificationService) MarkNotificationAsRead(ctx context.Context, notificationID int) error {
	notification, err := s.notificationRepo.GetByID(ctx, notificationID)
	if err != nil {
		return err
	}

	if notification == nil {
		return ErrNotificationNotFound
	}

	notification.IsRead = utils.BoolPtr(true)
	return s.notificationRepo.Update(ctx, notificationID, notification)
}

// GetUnreadNotificationCount gets the count of unread notifications for a recipient
func (s *NotificationService) GetUnreadNotificationCount(ctx context.Context, recipientID int64) (int64, error) {
	return s.notificationRepo.Count(ctx, []repository.Filter{
		repository.Eq("recipient_id", recipientID),
		repository.Eq("is_read", false),
	})
}

// CreatePushNotification creates a new push notification
func (s *NotificationService) CreatePushNotification(ctx context.Context, push *entity.Push) error {
	// Validate required fields
	if push.Title == nil {
		return errors.New("push title is required")
	}
	if push.Message == nil {
		return errors.New("push message is required")
	}
	if push.Type == "" {
		return errors.New("push type is required")
	}

	// Validate push type
	if !s.isValidPushType(push.Type) {
		return ErrInvalidPushType
	}

	// Set default values
	now := time.Now()
	push.CreatedAt = &now
	push.UpdatedAt = &now
	if push.Status == nil {
		push.Status = utils.StringPtr("DRAFT")
	}
	if push.IsSent == nil {
		sent := false
		push.IsSent = &sent
	}

	return s.pushRepo.Create(ctx, push)
}

// SendPushNotification sends a push notification immediately
func (s *NotificationService) SendPushNotification(ctx context.Context, pushID int) error {
	push, err := s.pushRepo.GetByID(ctx, pushID)
	if err != nil {
		return err
	}
	if push == nil {
		return ErrPushNotFound
	}

	if push.IsSent != nil && *push.IsSent {
		return ErrPushAlreadySent
	}

	// Update push status
	push.Status = utils.StringPtr("SENDING")
	push.SentAt = utils.TimePtr(time.Now())
	push.UpdatedAt = utils.TimePtr(time.Now())
	err = s.pushRepo.Update(ctx, push.ID, push)
	if err != nil {
		return err
	}

	// Send to individual member or group
	if push.MemberID != nil {
		return s.sendToMember(ctx, push, *push.MemberID)
	}

	if push.GroupID != nil {
		return s.sendToGroup(ctx, push, *push.GroupID)
	}

	// Send to all members (broadcast)
	return s.sendBroadcast(ctx, push)
}

// SchedulePushNotification schedules a push notification for later delivery
func (s *NotificationService) SchedulePushNotification(ctx context.Context, pushID int, scheduledAt time.Time) error {
	push, err := s.pushRepo.GetByID(ctx, pushID)
	if err != nil {
		return err
	}
	if push == nil {
		return ErrPushNotFound
	}

	push.Status = utils.StringPtr("SCHEDULED")
	push.ScheduledAt = &scheduledAt
	push.UpdatedAt = utils.TimePtr(time.Now())

	return s.pushRepo.Update(ctx, pushID, push)
}

// ProcessScheduledPushes processes all scheduled push notifications that are due
func (s *NotificationService) ProcessScheduledPushes(ctx context.Context) error {
	scheduledPushes, err := s.pushRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("status", "SCHEDULED"),
		},
	})
	if err != nil {
		return err
	}

	now := time.Now()
	for _, push := range scheduledPushes {
		if push.ScheduledAt != nil && push.ScheduledAt.Before(now) {
			err = s.SendPushNotification(ctx, push.ID)
			if err != nil {
				// Log error but continue processing other pushes
				continue
			}
		}
	}

	return nil
}

// CreatePushGroup creates a new push group
func (s *NotificationService) CreatePushGroup(ctx context.Context, group *entity.PushGroup) error {
	// Validate required fields
	if group.Name == nil {
		return errors.New("group name is required")
	}

	// Set default values
	now := time.Now()
	group.CreatedAt = &now
	group.UpdatedAt = &now
	if group.IsActive == nil {
		active := true
		group.IsActive = &active
	}

	return s.pushGroupRepo.Create(ctx, group)
}

/*
// AddMemberToGroup adds a member to a push group
func (s *NotificationService) AddMemberToGroup(ctx context.Context, groupID, memberID int) error {
	// Validate group exists
	group, err := s.pushGroupRepo.GetByID(ctx, groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return ErrPushGroupNotFound
	}

	// Check if member already exists in group
	existingMember, err := s.pushGroupRepo.GetByID(ctx, groupID)
	if err != nil {
		return err
	}
	if existingMember != nil {
		return ErrMemberAlreadyInGroup
	}

	return s.pushGroupRepo.Create(ctx, &entity.PushGroup{
		GroupID:  groupID,
		MemberID: memberID,
	})
}
*/

/*
// RemoveMemberFromGroup removes a member from a push group
func (s *NotificationService) RemoveMemberFromGroup(ctx context.Context, groupID, memberID int) error {
	return s.pushGroupRepo.Delete(ctx, &entity.PushGroup{
		GroupID:  groupID,
		MemberID: memberID,
	})
}
*/

// GetGroupMembers retrieves all members in a push group
func (s *NotificationService) GetGroupMembers(ctx context.Context, groupID int) ([]int, error) {
	members, err := s.pushGroupRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("group_id", groupID),
		},
	})
	if err != nil {
		return nil, err
	}

	var memberIDs []int
	for _, member := range members {
		memberIDs = append(memberIDs, member.ID)
	}

	return memberIDs, nil
}

// GetMemberGroups retrieves all groups a member belongs to
func (s *NotificationService) GetMemberGroups(ctx context.Context, memberID int) ([]*entity.PushGroup, error) {
	return s.pushGroupRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("member_id", memberID),
		},
	})
}

// GetPushHistory retrieves push delivery history
func (s *NotificationService) GetPushHistory(ctx context.Context, pushID int, options *repository.QueryOptions) ([]*entity.PushHistory, error) {
	return s.pushHistoryRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("push_id", pushID),
		},
	})
}

// GetPushAnalytics retrieves analytics for a push notification
func (s *NotificationService) GetPushAnalytics(ctx context.Context, pushID int) (map[string]interface{}, error) {
	history, err := s.pushHistoryRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("push_id", pushID),
		},
	})
	if err != nil {
		return nil, err
	}

	analytics := map[string]interface{}{
		"total_deliveries": len(history),
		"delivered":        0,
		"failed":           0,
	}

	for _, h := range history {
		if *h.Status == "DELIVERED" {
			analytics["delivered"] = analytics["delivered"].(int) + 1
		} else if *h.Status == "FAILED" {
			analytics["failed"] = analytics["failed"].(int) + 1
		}
	}

	return analytics, nil
}

// RetryFailedDeliveries retries failed push deliveries
func (s *NotificationService) RetryFailedDeliveries(ctx context.Context, pushID int) error {
	failedDeliveries, err := s.pushHistoryRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("push_id", pushID),
			repository.Eq("status", "FAILED"),
		},
	})
	if err != nil {
		return err
	}

	for _, delivery := range failedDeliveries {
		if delivery.RetryCount < s.maxRetryAttempts {
			// Simulate retry delivery
			success := s.simulateDelivery(delivery)

			delivery.RetryCount++
			delivery.UpdatedAt = utils.TimePtr(time.Now())

			if success {
				delivery.Status = utils.StringPtr("DELIVERED")
				delivery.DeliveredAt = utils.TimePtr(time.Now())
			} else {
				delivery.Status = utils.StringPtr("FAILED")
				delivery.FailedAt = utils.TimePtr(time.Now())
				delivery.ErrorMessage = utils.StringPtr("Delivery failed after retry")
			}

			s.pushHistoryRepo.Update(ctx, delivery.ID, delivery)
		}
	}

	return nil
}

// Helper methods

func (s *NotificationService) sendToMember(ctx context.Context, push *entity.Push, memberID int) error {
	// Create push history record
	history := &entity.PushHistory{
		PushID:     push.ID,
		MemberID:   &memberID,
		Status:     utils.StringPtr("PENDING"),
		RetryCount: 0,
		CreatedAt:  utils.TimePtr(time.Now()),
		UpdatedAt:  utils.TimePtr(time.Now()),
	}

	err := s.pushHistoryRepo.Create(ctx, history)
	if err != nil {
		return err
	}

	// Simulate delivery
	success := s.simulateDelivery(history)

	if success {
		history.Status = utils.StringPtr("DELIVERED")
		history.DeliveredAt = utils.TimePtr(time.Now())
	} else {
		history.Status = utils.StringPtr("FAILED")
		history.FailedAt = utils.TimePtr(time.Now())
		history.ErrorMessage = utils.StringPtr("Delivery failed")
	}

	history.UpdatedAt = utils.TimePtr(time.Now())
	return s.pushHistoryRepo.Update(ctx, history.ID, history)
}

func (s *NotificationService) sendToGroup(ctx context.Context, push *entity.Push, groupID int) error {
	_, err := s.pushGroupRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("group_id", groupID),
		},
	})
	if err != nil {
		return err
	}

	// Send to all members in the group
	// for _, memberID := range members {
	// 	err = s.sendToMember(ctx, push, memberID)
	// 	if err != nil {
	// 		// Log error but continue with other members
	// 		continue
	// 	}
	// }

	// Update push status
	push.Status = utils.StringPtr("SENT")
	push.IsSent = utils.BoolPtr(true)
	push.UpdatedAt = utils.TimePtr(time.Now())
	return s.pushRepo.Update(ctx, push.ID, push)
}

func (s *NotificationService) sendBroadcast(ctx context.Context, push *entity.Push) error {
	// This is a simplified implementation
	// In real scenarios, you would get all active members and send to them

	// Update push status
	push.Status = utils.StringPtr("SENT")
	push.IsSent = utils.BoolPtr(true)
	push.UpdatedAt = utils.TimePtr(time.Now())
	return s.pushRepo.Update(ctx, push.ID, push)
}

func (s *NotificationService) isValidPushType(pushType string) bool {
	validTypes := []string{"GENERAL", "PROMOTIONAL", "TRANSACTIONAL", "REMINDER", "ALERT"}
	for _, t := range validTypes {
		if t == pushType {
			return true
		}
	}
	return false
}

func (s *NotificationService) simulateDelivery(history *entity.PushHistory) bool {
	// Simulate delivery success/failure (90% success rate)
	return utils.GenerateRandomInt(1, 10) <= 9
}

// GetNotificationsByType retrieves notifications by type
func (s *NotificationService) GetNotificationsByType(ctx context.Context, notificationType string, options *repository.QueryOptions) ([]*entity.Notification, error) {
	return s.notificationRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("type", notificationType),
		},
	})
}

// GetPendingNotifications retrieves all pending notifications
func (s *NotificationService) GetPendingNotifications(ctx context.Context) ([]*entity.Notification, error) {
	return s.notificationRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("status", "PENDING"),
		},
	})
}

// UpdateNotificationStatus updates the status of a notification
func (s *NotificationService) UpdateNotificationStatus(ctx context.Context, notificationID int, status string) error {
	notification, err := s.notificationRepo.GetByID(ctx, notificationID)
	if err != nil {
		return err
	}

	notification.Status = utils.StringPtr(status)
	return s.notificationRepo.Update(ctx, notificationID, notification)
}

// GetPushNotificationsByMember retrieves push notifications for a specific member
func (s *NotificationService) GetPushNotificationsByMember(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.Push, error) {
	return s.pushRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("member_id", memberID),
		},
	})
}
