package repository

import (
	"context"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
)

// NotificationRepository defines the interface for notification data operations
type NotificationRepository interface {
	Create(ctx context.Context, notification *entity.Notification) error
	GetByID(ctx context.Context, id int) (*entity.Notification, error)
	Update(ctx context.Context, notification *entity.Notification) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Notification, error)
	GetByType(ctx context.Context, notificationType string, options *repository.QueryOptions) ([]*entity.Notification, error)
	GetByStatus(ctx context.Context, status string, options *repository.QueryOptions) ([]*entity.Notification, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.Notification, error)
	GetPendingNotifications(ctx context.Context) ([]*entity.Notification, error)
	GetScheduledNotifications(ctx context.Context) ([]*entity.Notification, error)
	UpdateStatus(ctx context.Context, notificationID int, status string) error
	MarkAsRead(ctx context.Context, notificationID int) error
	GetUnreadCount(ctx context.Context, recipientID int) (int, error)
}

// PushRepository defines the interface for push notification data operations
type PushRepository interface {
	Create(ctx context.Context, push *entity.Push) error
	GetByID(ctx context.Context, id int) (*entity.Push, error)
	Update(ctx context.Context, push *entity.Push) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Push, error)
	GetByType(ctx context.Context, pushType string, options *repository.QueryOptions) ([]*entity.Push, error)
	GetByStatus(ctx context.Context, status string, options *repository.QueryOptions) ([]*entity.Push, error)
	GetByMemberID(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.Push, error)
	GetScheduledPushes(ctx context.Context) ([]*entity.Push, error)
	GetPendingPushes(ctx context.Context) ([]*entity.Push, error)
	UpdateStatus(ctx context.Context, pushID int, status string) error
	GetPushStats(ctx context.Context) (map[string]interface{}, error)
}

// PushGroupRepository defines the interface for push group data operations
type PushGroupRepository interface {
	Create(ctx context.Context, pushGroup *entity.PushGroup) error
	GetByID(ctx context.Context, id int) (*entity.PushGroup, error)
	GetByName(ctx context.Context, name string) (*entity.PushGroup, error)
	Update(ctx context.Context, pushGroup *entity.PushGroup) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.PushGroup, error)
	GetActiveGroups(ctx context.Context) ([]*entity.PushGroup, error)
	GetGroupsByMember(ctx context.Context, memberID int) ([]*entity.PushGroup, error)
	AddMemberToGroup(ctx context.Context, groupID, memberID int) error
	RemoveMemberFromGroup(ctx context.Context, groupID, memberID int) error
	GetGroupMembers(ctx context.Context, groupID int) ([]int, error)
	GetMemberGroups(ctx context.Context, memberID int) ([]*entity.PushGroup, error)
}

// PushGroupNotificationMixinsRepository defines the interface for push group notification mixins data operations
type PushGroupNotificationMixinsRepository interface {
	Create(ctx context.Context, mixin *entity.PushGroupNotificationMixins) error
	GetByID(ctx context.Context, id int) (*entity.PushGroupNotificationMixins, error)
	GetByGroupID(ctx context.Context, groupID int) ([]*entity.PushGroupNotificationMixins, error)
	GetByNotificationID(ctx context.Context, notificationID int) ([]*entity.PushGroupNotificationMixins, error)
	Update(ctx context.Context, mixin *entity.PushGroupNotificationMixins) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.PushGroupNotificationMixins, error)
	GetGroupNotifications(ctx context.Context, groupID int, options *repository.QueryOptions) ([]*entity.PushGroupNotificationMixins, error)
	GetNotificationGroups(ctx context.Context, notificationID int) ([]*entity.PushGroupNotificationMixins, error)
}

// PushHistoryRepository defines the interface for push history data operations
type PushHistoryRepository interface {
	Create(ctx context.Context, pushHistory *entity.PushHistory) error
	GetByID(ctx context.Context, id int) (*entity.PushHistory, error)
	GetByPushID(ctx context.Context, pushID int, options *repository.QueryOptions) ([]*entity.PushHistory, error)
	GetByMemberID(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.PushHistory, error)
	Update(ctx context.Context, pushHistory *entity.PushHistory) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.PushHistory, error)
	GetByStatus(ctx context.Context, status string, options *repository.QueryOptions) ([]*entity.PushHistory, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.PushHistory, error)
	GetDeliveryStats(ctx context.Context, pushID int) (map[string]int, error)
	GetFailedDeliveries(ctx context.Context, options *repository.QueryOptions) ([]*entity.PushHistory, error)
	GetSuccessfulDeliveries(ctx context.Context, pushID int) ([]*entity.PushHistory, error)
	UpdateDeliveryStatus(ctx context.Context, historyID int, status string, errorMessage *string) error
	GetPushAnalytics(ctx context.Context, pushID int) (map[string]interface{}, error)
}
