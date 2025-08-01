package entity

import (
	"time"
)

// Order represents an order entity
type Order struct {
	ID              int        `json:"id" db:"id"`
	Code            *string    `json:"code,omitempty" db:"code"`
	Source          string     `json:"source" db:"source"` // WEB, MOBILE, POS, API
	Status          string     `json:"status" db:"status"` // PENDING, CONFIRMED, PROCESSING, SHIPPED, DELIVERED, CANCELLED, REFUNDED
	MemberID        *int       `json:"member_id,omitempty" db:"member_id"`
	PromotionID     *int       `json:"promotion_id,omitempty" db:"promotion_id"`
	GuestEmail      *string    `json:"guest_email,omitempty" db:"guest_email"`
	GuestPhone      *string    `json:"guest_phone,omitempty" db:"guest_phone"`
	GuestName       *string    `json:"guest_name,omitempty" db:"guest_name"`
	Currency        *string    `json:"currency,omitempty" db:"currency"`
	ExchangeRate    *float64   `json:"exchange_rate,omitempty" db:"exchange_rate"`
	Subtotal        *float64   `json:"subtotal,omitempty" db:"subtotal"`
	TaxAmount       *float64   `json:"tax_amount,omitempty" db:"tax_amount"`
	SubtotalAmount  *float64   `json:"subtotal_amount,omitempty" db:"subtotal_amount"`
	ShippingAmount  *float64   `json:"shipping_amount,omitempty" db:"shipping_amount"`
	DiscountAmount  *float64   `json:"discount_amount,omitempty" db:"discount_amount"`
	TotalAmount     *float64   `json:"total_amount,omitempty" db:"total_amount"`
	PaidAmount      *float64   `json:"paid_amount,omitempty" db:"paid_amount"`
	RefundAmount    *float64   `json:"refund_amount,omitempty" db:"refund_amount"`
	PointsEarned    *int       `json:"points_earned,omitempty" db:"points_earned"`
	PointsRedeemed  *int       `json:"points_redeemed,omitempty" db:"points_redeemed"`
	CouponCode      *string    `json:"coupon_code,omitempty" db:"coupon_code"`
	CouponDiscount  *float64   `json:"coupon_discount,omitempty" db:"coupon_discount"`
	ShippingAddress *string    `json:"shipping_address,omitempty" db:"shipping_address"`
	BillingAddress  *string    `json:"billing_address,omitempty" db:"billing_address"`
	ShippingMethod  *string    `json:"shipping_method,omitempty" db:"shipping_method"`
	TrackingNumber  *string    `json:"tracking_number,omitempty" db:"tracking_number"`
	Notes           *string    `json:"notes,omitempty" db:"notes"`
	InternalNotes   *string    `json:"internal_notes,omitempty" db:"internal_notes"`
	OrderDate       *time.Time `json:"order_date,omitempty" db:"order_date"`
	ShippedDate     *time.Time `json:"shipped_date,omitempty" db:"shipped_date"`
	DeliveredDate   *time.Time `json:"delivered_date,omitempty" db:"delivered_date"`
	CancelledDate   *time.Time `json:"cancelled_date,omitempty" db:"cancelled_date"`
	CancelledReason *string    `json:"cancelled_reason,omitempty" db:"cancelled_reason"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy       *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy       *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// OrderItem represents order items
type OrderItem struct {
	ID             int        `json:"id" db:"id"`
	OrderID        int        `json:"order_id" db:"order_id"`
	ProductID      int        `json:"product_id" db:"product_id"`
	ProductName    *string    `json:"product_name,omitempty" db:"product_name"`
	ProductSKU     *string    `json:"product_sku,omitempty" db:"product_sku"`
	ProductImage   *string    `json:"product_image,omitempty" db:"product_image"`
	Quantity       int        `json:"quantity" db:"quantity"`
	UnitPrice      *float64   `json:"unit_price,omitempty" db:"unit_price"`
	TotalPrice     *float64   `json:"total_price,omitempty" db:"total_price"`
	DiscountAmount *float64   `json:"discount_amount,omitempty" db:"discount_amount"`
	TaxAmount      *float64   `json:"tax_amount,omitempty" db:"tax_amount"`
	Options        *string    `json:"options,omitempty" db:"options"`
	Notes          *string    `json:"notes,omitempty" db:"notes"`
	CreatedAt      *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// Shipment represents order shipments
type Shipment struct {
	ID             int        `json:"id" db:"id"`
	OrderID        int        `json:"order_id" db:"order_id"`
	Code           *string    `json:"code,omitempty" db:"code"`
	Carrier        *string    `json:"carrier,omitempty" db:"carrier"`
	Service        *string    `json:"service,omitempty" db:"service"`
	TrackingNumber *string    `json:"tracking_number,omitempty" db:"tracking_number"`
	TrackingURL    *string    `json:"tracking_url,omitempty" db:"tracking_url"`
	Status         *string    `json:"status,omitempty" db:"status"`
	Weight         *float64   `json:"weight,omitempty" db:"weight"`
	WeightUnit     *string    `json:"weight_unit,omitempty" db:"weight_unit"`
	Dimensions     *string    `json:"dimensions,omitempty" db:"dimensions"`
	Cost           *float64   `json:"cost,omitempty" db:"cost"`
	ShippedDate    *time.Time `json:"shipped_date,omitempty" db:"shipped_date"`
	DeliveredDate  *time.Time `json:"delivered_date,omitempty" db:"delivered_date"`
	EstimatedDate  *time.Time `json:"estimated_date,omitempty" db:"estimated_date"`
	Notes          *string    `json:"notes,omitempty" db:"notes"`
	CreatedAt      *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy      *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy      *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Invoice represents order invoices
type Invoice struct {
	ID             int        `json:"id" db:"id"`
	OrderID        int        `json:"order_id" db:"order_id"`
	Code           *string    `json:"code,omitempty" db:"code"`
	Status         string     `json:"status" db:"status"` // DRAFT, SENT, PAID, OVERDUE, CANCELLED
	Type           *string    `json:"type,omitempty" db:"type"`
	Currency       *string    `json:"currency,omitempty" db:"currency"`
	ExchangeRate   *float64   `json:"exchange_rate,omitempty" db:"exchange_rate"`
	Subtotal       *float64   `json:"subtotal,omitempty" db:"subtotal"`
	TaxAmount      *float64   `json:"tax_amount,omitempty" db:"tax_amount"`
	DiscountAmount *float64   `json:"discount_amount,omitempty" db:"discount_amount"`
	TotalAmount    *float64   `json:"total_amount,omitempty" db:"total_amount"`
	PaidAmount     *float64   `json:"paid_amount,omitempty" db:"paid_amount"`
	DueAmount      *float64   `json:"due_amount,omitempty" db:"due_amount"`
	IssueDate      *time.Time `json:"issue_date,omitempty" db:"issue_date"`
	DueDate        *time.Time `json:"due_date,omitempty" db:"due_date"`
	PaidDate       *time.Time `json:"paid_date,omitempty" db:"paid_date"`
	Notes          *string    `json:"notes,omitempty" db:"notes"`
	Terms          *string    `json:"terms,omitempty" db:"terms"`
	CreatedAt      *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy      *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy      *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// InvoicePayment represents invoice payments
type InvoicePayment struct {
	ID            int        `json:"id" db:"id"`
	InvoiceID     int        `json:"invoice_id" db:"invoice_id"`
	PaymentID     int        `json:"payment_id" db:"payment_id"`
	Amount        *float64   `json:"amount,omitempty" db:"amount"`
	AllocatedDate *time.Time `json:"allocated_date,omitempty" db:"allocated_date"`
	CreatedAt     *time.Time `json:"created_at,omitempty" db:"created_at"`
	CreatedBy     *int       `json:"created_by,omitempty" db:"created_by"`
}

// Payment represents payments
type Payment struct {
	ID               int        `json:"id" db:"id"`
	OrderID          *int       `json:"order_id,omitempty" db:"order_id"`
	InvoiceID        *int       `json:"invoice_id,omitempty" db:"invoice_id"`
	TransactionID    *string    `json:"transaction_id,omitempty" db:"transaction_id"`
	Code             *string    `json:"code,omitempty" db:"code"`
	Method           string     `json:"method" db:"method"` // CREDIT_CARD, BANK_TRANSFER, CASH, POINTS, etc.
	Status           string     `json:"status" db:"status"` // PENDING, PROCESSING, COMPLETED, FAILED, CANCELLED, REFUNDED
	Gateway          *string    `json:"gateway,omitempty" db:"gateway"`
	GatewayReference *string    `json:"gateway_reference,omitempty" db:"gateway_reference"`
	Currency         *string    `json:"currency,omitempty" db:"currency"`
	ExchangeRate     *float64   `json:"exchange_rate,omitempty" db:"exchange_rate"`
	Amount           *float64   `json:"amount,omitempty" db:"amount"`
	Fee              *float64   `json:"fee,omitempty" db:"fee"`
	NetAmount        *float64   `json:"net_amount,omitempty" db:"net_amount"`
	RefundAmount     *float64   `json:"refund_amount,omitempty" db:"refund_amount"`
	ProcessedDate    *time.Time `json:"processed_date,omitempty" db:"processed_date"`
	FailedReason     *string    `json:"failed_reason,omitempty" db:"failed_reason"`
	Notes            *string    `json:"notes,omitempty" db:"notes"`
	Metadata         *string    `json:"metadata,omitempty" db:"metadata"`
	PaidAt           *time.Time `json:"paid_at,omitempty" db:"paid_at"`
	FailedAt         *time.Time `json:"failed_at,omitempty" db:"failed_at"`
	CreatedAt        *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy        *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy        *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Promotion represents promotions and discounts
type Promotion struct {
	ID                    int        `json:"id" db:"id"`
	Type                  *string    `json:"type,omitempty" db:"type"`
	Code                  *string    `json:"code,omitempty" db:"code"`
	Name                  *string    `json:"name,omitempty" db:"name"`
	Description           *string    `json:"description,omitempty" db:"description"`
	DiscountType          *string    `json:"discount_type,omitempty" db:"discount_type"` // PERCENTAGE, FIXED, FREE_SHIPPING
	DiscountValue         *float64   `json:"discount_value,omitempty" db:"discount_value"`
	MinOrderAmount        *float64   `json:"min_order_amount,omitempty" db:"min_order_amount"`
	MaxDiscountAmount     *float64   `json:"max_discount_amount,omitempty" db:"max_discount_amount"`
	UsageLimit            *int       `json:"usage_limit,omitempty" db:"usage_limit"`
	UsageCount            *int       `json:"usage_count,omitempty" db:"usage_count"`
	UsageLimitPerCustomer *int       `json:"usage_limit_per_customer,omitempty" db:"usage_limit_per_customer"`
	IsActive              *bool      `json:"is_active,omitempty" db:"is_active"`
	IsPublic              *bool      `json:"is_public,omitempty" db:"is_public"`
	StartDate             *time.Time `json:"start_date,omitempty" db:"start_date"`
	EndDate               *time.Time `json:"end_date,omitempty" db:"end_date"`
	Conditions            *string    `json:"conditions,omitempty" db:"conditions"`
	Actions               *string    `json:"actions,omitempty" db:"actions"`
	CreatedAt             *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt             *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy             *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy             *int       `json:"updated_by,omitempty" db:"updated_by"`
}
