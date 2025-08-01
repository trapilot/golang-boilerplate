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
	ErrOrderNotFound          = errors.New("order not found")
	ErrInvalidOrderStatus     = errors.New("invalid order status")
	ErrOrderAlreadyPaid       = errors.New("order already paid")
	ErrOrderCannotCancel      = errors.New("order cannot be cancelled")
	ErrInvoiceNotFound        = errors.New("invoice not found")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrPaymentFailed          = errors.New("payment failed")
	ErrPromotionNotFound      = errors.New("promotion not found")
	ErrPromotionExpired       = errors.New("promotion expired")
	ErrPromotionNotApplicable = errors.New("promotion not applicable")
	ErrShipmentNotFound       = errors.New("shipment not found")
)

// OrderService provides business logic for order operations
type OrderService struct {
	orderRepo           repository.BaseRepository[entity.Order]
	orderItemRepo       repository.BaseRepository[entity.OrderItem]
	shipmentRepo        repository.BaseRepository[entity.Shipment]
	invoiceRepo         repository.BaseRepository[entity.Invoice]
	invoicePaymentRepo  repository.BaseRepository[entity.InvoicePayment]
	paymentRepo         repository.BaseRepository[entity.Payment]
	promotionRepo       repository.BaseRepository[entity.Promotion]
	orderNumberPrefix   string
	invoiceNumberPrefix string
	taxRate             float64
	shippingRate        float64
}

// NewOrderService creates a new order service instance
func NewOrderService(
	orderRepo repository.BaseRepository[entity.Order],
	orderItemRepo repository.BaseRepository[entity.OrderItem],
	shipmentRepo repository.BaseRepository[entity.Shipment],
	invoiceRepo repository.BaseRepository[entity.Invoice],
	invoicePaymentRepo repository.BaseRepository[entity.InvoicePayment],
	paymentRepo repository.BaseRepository[entity.Payment],
	promotionRepo repository.BaseRepository[entity.Promotion],
) *OrderService {
	return &OrderService{
		orderRepo:           orderRepo,
		orderItemRepo:       orderItemRepo,
		shipmentRepo:        shipmentRepo,
		invoiceRepo:         invoiceRepo,
		invoicePaymentRepo:  invoicePaymentRepo,
		paymentRepo:         paymentRepo,
		promotionRepo:       promotionRepo,
		orderNumberPrefix:   "ORD",
		invoiceNumberPrefix: "INV",
		taxRate:             0.1, // 10% tax
		shippingRate:        5.0, // $5 shipping
	}
}

// CreateOrder creates a new order with validation
func (s *OrderService) CreateOrder(ctx context.Context, order *entity.Order, items []*entity.OrderItem) error {
	// Validate required fields
	if len(items) == 0 {
		return errors.New("order must have at least one item")
	}

	// Calculate totals
	subtotal := s.calculateSubtotal(items)
	tax := subtotal * s.taxRate
	shipping := s.shippingRate
	total := subtotal + tax + shipping

	// Apply promotion if provided
	if order.PromotionID != nil {
		promotion, err := s.promotionRepo.GetByID(ctx, *order.PromotionID)
		if err != nil || promotion == nil {
			return ErrPromotionNotFound
		}

		discount, err := s.calculatePromotionDiscount(promotion, subtotal)
		if err != nil {
			return err
		}

		order.DiscountAmount = &discount
		total -= discount
	}

	// Set calculated values
	order.SubtotalAmount = &subtotal
	order.TaxAmount = &tax
	order.ShippingAmount = &shipping
	order.TotalAmount = &total

	// Set default values
	now := time.Now()
	order.CreatedAt = &now
	order.UpdatedAt = &now
	if order.Status == "" {
		order.Status = "PENDING"
	}
	if order.Source == "" {
		order.Source = "WEB"
	}

	// Create order
	err := s.orderRepo.Create(ctx, order)
	if err != nil {
		return err
	}

	// Create order items
	for _, item := range items {
		item.OrderID = order.ID
		item.CreatedAt = &now
		item.UpdatedAt = &now
		err = s.orderItemRepo.Create(ctx, item)
		if err != nil {
			return err
		}
	}

	// Increment promotion usage if applicable
	if order.PromotionID != nil {
		err = s.promotionRepo.Increment(ctx, *order.PromotionID, map[string]int64{
			"UsageCount": 1,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// GetOrderByID retrieves an order by ID with items
func (s *OrderService) GetOrderByID(ctx context.Context, id int) (*entity.Order, []*entity.OrderItem, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if order == nil {
		return nil, nil, ErrOrderNotFound
	}

	items, err := s.orderItemRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("OrderID", id),
		},
	})
	if err != nil {
		return order, nil, err
	}

	return order, items, nil
}

// GetOrdersByMember retrieves orders for a specific member
func (s *OrderService) GetOrdersByMember(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.Order, error) {
	return s.orderRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
}

// UpdateOrderStatus updates the status of an order
func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID int, status string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}

	// Validate status transition
	if !s.isValidStatusTransition(order.Status, status) {
		return ErrInvalidOrderStatus
	}

	order.Status = status
	return s.orderRepo.Update(ctx, orderID, order)
}

// CancelOrder cancels an order if possible
func (s *OrderService) CancelOrder(ctx context.Context, orderID int, reason string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}

	// Check if order can be cancelled
	if !s.canCancelOrder(order.Status) {
		return ErrOrderCannotCancel
	}

	// Update order status
	order.Status = "CANCELLED"
	order.CancelledReason = &reason
	order.CancelledDate = utils.TimePtr(time.Now())
	order.UpdatedAt = utils.TimePtr(time.Now())

	return s.orderRepo.Update(ctx, order.ID, order)
}

// CreateInvoice creates an invoice for an order
func (s *OrderService) CreateInvoice(ctx context.Context, orderID int) (*entity.Invoice, error) {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrOrderNotFound
	}

	// Check if invoice already exists
	existingInvoices, _ := s.invoiceRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("OrderID", orderID),
		},
	})
	if len(existingInvoices) > 0 {
		return existingInvoices[0], nil
	}

	invoice := &entity.Invoice{
		OrderID:     orderID,
		TotalAmount: order.TotalAmount,
		Status:      "PENDING",
		DueDate:     utils.TimePtr(time.Now().AddDate(0, 0, 30)), // 30 days due
		CreatedAt:   utils.TimePtr(time.Now()),
		UpdatedAt:   utils.TimePtr(time.Now()),
	}

	err = s.invoiceRepo.Create(ctx, invoice)
	if err != nil {
		return nil, err
	}

	return invoice, nil
}

// ProcessPayment processes a payment for an order
func (s *OrderService) ProcessPayment(ctx context.Context, payment *entity.Payment) error {
	// Validate required fields
	if payment.OrderID == nil {
		return errors.New("order ID is required")
	}
	if payment.Amount == nil || *payment.Amount <= 0 {
		return errors.New("payment amount must be greater than 0")
	}
	if payment.Method == "" {
		return errors.New("payment method is required")
	}

	// Get order
	order, err := s.orderRepo.GetByID(ctx, payment.OrderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}

	// Generate transaction ID if not provided
	if payment.TransactionID == nil {
		payment.TransactionID = utils.StringPtr(s.generateTransactionID())
	}

	// Set default values
	now := time.Now()
	payment.CreatedAt = &now
	payment.UpdatedAt = &now
	if payment.Status == "" {
		payment.Status = "PENDING"
	}

	// Create payment record
	err = s.paymentRepo.Create(ctx, payment)
	if err != nil {
		return err
	}

	// Process payment based on method
	success := s.processPaymentByMethod(payment)
	if success {
		payment.Status = "COMPLETED"
		payment.PaidAt = &now

		// Update order status
		order.Status = "PAID"
		s.orderRepo.Update(ctx, payment.OrderID, order)
	} else {
		payment.Status = "FAILED"
		payment.FailedAt = &now
	}

	payment.UpdatedAt = &now
	return s.paymentRepo.Update(ctx, payment.OrderID, payment)
}

// CreateShipment creates a shipment for an order
func (s *OrderService) CreateShipment(ctx context.Context, shipment *entity.Shipment) error {
	// Validate required fields
	if shipment.OrderID == 0 {
		return errors.New("order ID is required")
	}

	// Get order
	order, err := s.orderRepo.GetByID(ctx, shipment.OrderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}

	// Generate tracking number if not provided
	if shipment.TrackingNumber == nil {
		shipment.TrackingNumber = utils.StringPtr(s.generateTrackingNumber())
	}

	// Set default values
	now := time.Now()
	shipment.CreatedAt = &now
	shipment.UpdatedAt = &now
	if shipment.Status == nil {
		shipment.Status = utils.StringPtr("PREPARING")
	}

	err = s.shipmentRepo.Create(ctx, shipment)
	if err != nil {
		return err
	}

	// Update order status
	shipment.Status = utils.StringPtr("SHIPPED")
	return s.orderRepo.Update(ctx, shipment.OrderID, order)
}

// TrackShipment retrieves shipment tracking information
func (s *OrderService) TrackShipment(ctx context.Context, trackingNumber string) (*entity.Shipment, error) {
	shipment, err := s.shipmentRepo.GetByField(ctx, "TrackingNumber", trackingNumber)
	if err != nil {
		return nil, err
	}
	if shipment == nil {
		return nil, ErrShipmentNotFound
	}

	return shipment, nil
}

// ValidatePromotion validates a promotion code for an order
func (s *OrderService) ValidatePromotion(ctx context.Context, code string, memberID *int, orderAmount float64) (*entity.Promotion, error) {
	promotion, err := s.promotionRepo.GetByField(ctx, "Code", code)
	if err != nil {
		return nil, err
	}
	if promotion == nil {
		return nil, ErrPromotionNotFound
	}

	return promotion, nil
}

// GetOrderStats retrieves order statistics
func (s *OrderService) GetOrderStats(ctx context.Context, memberID *int) (map[string]interface{}, error) {
	stats := map[string]interface{}{
		"TotalOrders": 0,
		"TotalAmount": 0.0,
	}

	orders, err := s.orderRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
	if err != nil {
		return nil, err
	}

	for _, order := range orders {
		stats["TotalOrders"] = int(stats["TotalOrders"].(int64) + 1)
		stats["TotalAmount"] = stats["TotalAmount"].(float64) + *order.TotalAmount
	}

	return stats, nil
}

// Helper methods

func (s *OrderService) calculateSubtotal(items []*entity.OrderItem) float64 {
	var subtotal float64
	for _, item := range items {
		if item.UnitPrice != nil {
			subtotal += *item.UnitPrice * float64(item.Quantity)
		}
	}
	return subtotal
}

func (s *OrderService) calculatePromotionDiscount(promotion *entity.Promotion, subtotal float64) (float64, error) {
	if promotion.EndDate != nil && promotion.EndDate.Before(time.Now()) {
		return 0, ErrPromotionExpired
	}

	if promotion.MinOrderAmount != nil && subtotal < *promotion.MinOrderAmount {
		return 0, ErrPromotionNotApplicable
	}

	if promotion.DiscountType == utils.StringPtr("PERCENTAGE") && promotion.DiscountValue != nil {
		discount := subtotal * (*promotion.DiscountValue / 100)
		if promotion.MaxDiscountAmount != nil && discount > *promotion.MaxDiscountAmount {
			discount = *promotion.MaxDiscountAmount
		}
		return discount, nil
	}

	if promotion.DiscountType == utils.StringPtr("FIXED") && promotion.DiscountValue != nil {
		return *promotion.DiscountValue, nil
	}

	return 0, nil
}

func (s *OrderService) isValidStatusTransition(currentStatus, newStatus string) bool {
	validTransitions := map[string][]string{
		"PENDING":   {"CONFIRMED", "CANCELLED"},
		"CONFIRMED": {"PAID", "CANCELLED"},
		"PAID":      {"SHIPPED", "CANCELLED"},
		"SHIPPED":   {"DELIVERED", "RETURNED"},
		"DELIVERED": {"COMPLETED", "RETURNED"},
		"CANCELLED": {},
		"RETURNED":  {"REFUNDED"},
		"REFUNDED":  {},
		"COMPLETED": {},
	}

	allowedStatuses, exists := validTransitions[currentStatus]
	if !exists {
		return false
	}

	for _, status := range allowedStatuses {
		if status == newStatus {
			return true
		}
	}
	return false
}

func (s *OrderService) canCancelOrder(status string) bool {
	cancellableStatuses := []string{"PENDING", "CONFIRMED", "PAID"}
	for _, s := range cancellableStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func (s *OrderService) processPaymentByMethod(payment *entity.Payment) bool {
	// This is a simplified implementation
	// In real scenarios, you would integrate with payment gateways
	switch payment.Method {
	case "CREDIT_CARD", "DEBIT_CARD":
		// Simulate card processing
		return true
	case "BANK_TRANSFER":
		// Simulate bank transfer
		return true
	case "DIGITAL_WALLET":
		// Simulate digital wallet
		return true
	default:
		return false
	}
}

func (s *OrderService) generateOrderNumber() string {
	return fmt.Sprintf("%s%d%s", s.orderNumberPrefix, time.Now().Unix(), utils.GenerateRandomString(4))
}

func (s *OrderService) generateInvoiceNumber() string {
	return fmt.Sprintf("%s%d%s", s.invoiceNumberPrefix, time.Now().Unix(), utils.GenerateRandomString(4))
}

func (s *OrderService) generateTransactionID() string {
	return fmt.Sprintf("TXN%d%s", time.Now().Unix(), utils.GenerateRandomString(6))
}

func (s *OrderService) generateTrackingNumber() string {
	return fmt.Sprintf("TRK%d%s", time.Now().Unix(), utils.GenerateRandomString(8))
}
