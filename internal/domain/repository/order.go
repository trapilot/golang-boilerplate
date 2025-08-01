package repository

import (
	"context"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
)

// OrderRepository defines the interface for order data operations
type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	GetByID(ctx context.Context, id int) (*entity.Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error)
	GetByMemberID(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.Order, error)
	Update(ctx context.Context, order *entity.Order) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Order, error)
	GetByStatus(ctx context.Context, status string, options *repository.QueryOptions) ([]*entity.Order, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.Order, error)
	UpdateStatus(ctx context.Context, orderID int, status string) error
	GetOrderStats(ctx context.Context, memberID *int) (map[string]interface{}, error)
	GetRecentOrders(ctx context.Context, limit int) ([]*entity.Order, error)
	GetOrdersByPromotion(ctx context.Context, promotionID int, options *repository.QueryOptions) ([]*entity.Order, error)
}

// OrderItemRepository defines the interface for order item data operations
type OrderItemRepository interface {
	Create(ctx context.Context, orderItem *entity.OrderItem) error
	GetByID(ctx context.Context, id int) (*entity.OrderItem, error)
	GetByOrderID(ctx context.Context, orderID int) ([]*entity.OrderItem, error)
	Update(ctx context.Context, orderItem *entity.OrderItem) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.OrderItem, error)
	GetOrderTotal(ctx context.Context, orderID int) (float64, error)
	GetOrderItemCount(ctx context.Context, orderID int) (int, error)
	GetTopSellingProducts(ctx context.Context, limit int) ([]*entity.OrderItem, error)
}

// ShipmentRepository defines the interface for shipment data operations
type ShipmentRepository interface {
	Create(ctx context.Context, shipment *entity.Shipment) error
	GetByID(ctx context.Context, id int) (*entity.Shipment, error)
	GetByOrderID(ctx context.Context, orderID int) ([]*entity.Shipment, error)
	GetByTrackingNumber(ctx context.Context, trackingNumber string) (*entity.Shipment, error)
	Update(ctx context.Context, shipment *entity.Shipment) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Shipment, error)
	GetByStatus(ctx context.Context, status string, options *repository.QueryOptions) ([]*entity.Shipment, error)
	UpdateStatus(ctx context.Context, shipmentID int, status string) error
	GetPendingShipments(ctx context.Context) ([]*entity.Shipment, error)
	GetShipmentsByCarrier(ctx context.Context, carrier string, options *repository.QueryOptions) ([]*entity.Shipment, error)
}

// InvoiceRepository defines the interface for invoice data operations
type InvoiceRepository interface {
	Create(ctx context.Context, invoice *entity.Invoice) error
	GetByID(ctx context.Context, id int) (*entity.Invoice, error)
	GetByInvoiceNumber(ctx context.Context, invoiceNumber string) (*entity.Invoice, error)
	GetByOrderID(ctx context.Context, orderID int) ([]*entity.Invoice, error)
	Update(ctx context.Context, invoice *entity.Invoice) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Invoice, error)
	GetByStatus(ctx context.Context, status string, options *repository.QueryOptions) ([]*entity.Invoice, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.Invoice, error)
	UpdateStatus(ctx context.Context, invoiceID int, status string) error
	GetOverdueInvoices(ctx context.Context) ([]*entity.Invoice, error)
	GetInvoiceStats(ctx context.Context) (map[string]interface{}, error)
}

// InvoicePaymentRepository defines the interface for invoice payment data operations
type InvoicePaymentRepository interface {
	Create(ctx context.Context, invoicePayment *entity.InvoicePayment) error
	GetByID(ctx context.Context, id int) (*entity.InvoicePayment, error)
	GetByInvoiceID(ctx context.Context, invoiceID int) ([]*entity.InvoicePayment, error)
	GetByPaymentID(ctx context.Context, paymentID int) ([]*entity.InvoicePayment, error)
	Update(ctx context.Context, invoicePayment *entity.InvoicePayment) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.InvoicePayment, error)
	GetTotalPaidAmount(ctx context.Context, invoiceID int) (float64, error)
	GetOutstandingAmount(ctx context.Context, invoiceID int) (float64, error)
}

// PaymentRepository defines the interface for payment data operations
type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	GetByID(ctx context.Context, id int) (*entity.Payment, error)
	GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error)
	GetByOrderID(ctx context.Context, orderID int) ([]*entity.Payment, error)
	GetByMemberID(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.Payment, error)
	Update(ctx context.Context, payment *entity.Payment) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Payment, error)
	GetByStatus(ctx context.Context, status string, options *repository.QueryOptions) ([]*entity.Payment, error)
	GetByMethod(ctx context.Context, method string, options *repository.QueryOptions) ([]*entity.Payment, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.Payment, error)
	UpdateStatus(ctx context.Context, paymentID int, status string) error
	GetPendingPayments(ctx context.Context) ([]*entity.Payment, error)
	GetPaymentStats(ctx context.Context) (map[string]interface{}, error)
	GetRefundablePayments(ctx context.Context, orderID int) ([]*entity.Payment, error)
}

// PromotionRepository defines the interface for promotion data operations
type PromotionRepository interface {
	Create(ctx context.Context, promotion *entity.Promotion) error
	GetByID(ctx context.Context, id int) (*entity.Promotion, error)
	GetByCode(ctx context.Context, code string) (*entity.Promotion, error)
	Update(ctx context.Context, promotion *entity.Promotion) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Promotion, error)
	GetActivePromotions(ctx context.Context) ([]*entity.Promotion, error)
	GetByType(ctx context.Context, promotionType string, options *repository.QueryOptions) ([]*entity.Promotion, error)
	GetByDateRange(ctx context.Context, startDate, endDate string, options *repository.QueryOptions) ([]*entity.Promotion, error)
	ValidatePromotion(ctx context.Context, code string, memberID *int, orderAmount float64) (*entity.Promotion, error)
	IncrementUsage(ctx context.Context, promotionID int) error
	GetPromotionUsage(ctx context.Context, promotionID int) (int, error)
	GetExpiredPromotions(ctx context.Context) ([]*entity.Promotion, error)
	GetPromotionsByProduct(ctx context.Context, productID int) ([]*entity.Promotion, error)
}
