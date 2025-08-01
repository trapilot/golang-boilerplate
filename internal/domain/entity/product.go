package entity

import (
	"time"
)

// Product represents a product entity
type Product struct {
	ID               int        `json:"id" db:"id"`
	Type             string     `json:"type" db:"type"` // PHYSICAL, DIGITAL, SERVICE
	Code             *string    `json:"code,omitempty" db:"code"`
	Name             *string    `json:"name,omitempty" db:"name"`
	Description      *string    `json:"description,omitempty" db:"description"`
	ShortDescription *string    `json:"short_description,omitempty" db:"short_description"`
	Slug             *string    `json:"slug,omitempty" db:"slug"`
	SKU              *string    `json:"sku,omitempty" db:"sku"`
	Barcode          *string    `json:"barcode,omitempty" db:"barcode"`
	Price            *float64   `json:"price,omitempty" db:"price"`
	ComparePrice     *float64   `json:"compare_price,omitempty" db:"compare_price"`
	CostPrice        *float64   `json:"cost_price,omitempty" db:"cost_price"`
	Weight           *float64   `json:"weight,omitempty" db:"weight"`
	WeightUnit       *string    `json:"weight_unit,omitempty" db:"weight_unit"`
	Dimensions       *string    `json:"dimensions,omitempty" db:"dimensions"`
	Stock            *int       `json:"stock,omitempty" db:"stock"`
	MinStock         *int       `json:"min_stock,omitempty" db:"min_stock"`
	MaxStock         *int       `json:"max_stock,omitempty" db:"max_stock"`
	IsTrackStock     *bool      `json:"is_track_stock,omitempty" db:"is_track_stock"`
	IsActive         *bool      `json:"is_active,omitempty" db:"is_active"`
	IsVisible        *bool      `json:"is_visible,omitempty" db:"is_visible"`
	IsFeatured       *bool      `json:"is_featured,omitempty" db:"is_featured"`
	IsDigital        *bool      `json:"is_digital,omitempty" db:"is_digital"`
	RequiresShipping *bool      `json:"requires_shipping,omitempty" db:"requires_shipping"`
	TaxClass         *string    `json:"tax_class,omitempty" db:"tax_class"`
	MetaTitle        *string    `json:"meta_title,omitempty" db:"meta_title"`
	MetaDescription  *string    `json:"meta_description,omitempty" db:"meta_description"`
	MetaKeywords     *string    `json:"meta_keywords,omitempty" db:"meta_keywords"`
	Tags             *string    `json:"tags,omitempty" db:"tags"`
	Attributes       *string    `json:"attributes,omitempty" db:"attributes"`
	Variants         *string    `json:"variants,omitempty" db:"variants"`
	ExpiryType       *string    `json:"expiry_type,omitempty" db:"expiry_type"` // NEVER, DATE, DAYS
	ExpiryDate       *time.Time `json:"expiry_date,omitempty" db:"expiry_date"`
	ExpiryDays       *int       `json:"expiry_days,omitempty" db:"expiry_days"`
	CategoryID       *int       `json:"category_id,omitempty" db:"category_id"`
	BrandID          *int       `json:"brand_id,omitempty" db:"brand_id"`
	Sorting          *int       `json:"sorting,omitempty" db:"sorting"`
	ViewCount        *int       `json:"view_count,omitempty" db:"view_count"`
	SaleCount        *int       `json:"sale_count,omitempty" db:"sale_count"`
	Rating           *float64   `json:"rating,omitempty" db:"rating"`
	ReviewCount      *int       `json:"review_count,omitempty" db:"review_count"`
	CreatedAt        *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy        *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy        *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// ProductLanguage represents product translations
type ProductLanguage struct {
	ID               int     `json:"id" db:"id"`
	ProductID        int     `json:"product_id" db:"product_id"`
	Language         string  `json:"language" db:"language"`
	Name             *string `json:"name,omitempty" db:"name"`
	Description      *string `json:"description,omitempty" db:"description"`
	ShortDescription *string `json:"short_description,omitempty" db:"short_description"`
	MetaTitle        *string `json:"meta_title,omitempty" db:"meta_title"`
	MetaDescription  *string `json:"meta_description,omitempty" db:"meta_description"`
	MetaKeywords     *string `json:"meta_keywords,omitempty" db:"meta_keywords"`
}

// ProductMedia represents product media files
type ProductMedia struct {
	ID        int        `json:"id" db:"id"`
	ProductID int        `json:"product_id" db:"product_id"`
	MediaID   int        `json:"media_id" db:"media_id"`
	Type      *string    `json:"type,omitempty" db:"type"` // IMAGE, VIDEO, DOCUMENT
	Position  *int       `json:"position,omitempty" db:"position"`
	IsMain    *bool      `json:"is_main,omitempty" db:"is_main"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
}

// ProductCategory represents product categories
type ProductCategory struct {
	ID              int        `json:"id" db:"id"`
	ParentID        *int       `json:"parent_id,omitempty" db:"parent_id"`
	Name            *string    `json:"name,omitempty" db:"name"`
	Description     *string    `json:"description,omitempty" db:"description"`
	Slug            *string    `json:"slug,omitempty" db:"slug"`
	Image           *string    `json:"image,omitempty" db:"image"`
	Icon            *string    `json:"icon,omitempty" db:"icon"`
	IsActive        *bool      `json:"is_active,omitempty" db:"is_active"`
	IsVisible       *bool      `json:"is_visible,omitempty" db:"is_visible"`
	MetaTitle       *string    `json:"meta_title,omitempty" db:"meta_title"`
	MetaDescription *string    `json:"meta_description,omitempty" db:"meta_description"`
	MetaKeywords    *string    `json:"meta_keywords,omitempty" db:"meta_keywords"`
	Sorting         *int       `json:"sorting,omitempty" db:"sorting"`
	Level           *int       `json:"level,omitempty" db:"level"`
	Path            *string    `json:"path,omitempty" db:"path"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy       *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy       *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// ProductBrand represents product brands
type ProductBrand struct {
	ID              int        `json:"id" db:"id"`
	Name            *string    `json:"name,omitempty" db:"name"`
	Description     *string    `json:"description,omitempty" db:"description"`
	Slug            *string    `json:"slug,omitempty" db:"slug"`
	Logo            *string    `json:"logo,omitempty" db:"logo"`
	Website         *string    `json:"website,omitempty" db:"website"`
	IsActive        *bool      `json:"is_active,omitempty" db:"is_active"`
	MetaTitle       *string    `json:"meta_title,omitempty" db:"meta_title"`
	MetaDescription *string    `json:"meta_description,omitempty" db:"meta_description"`
	MetaKeywords    *string    `json:"meta_keywords,omitempty" db:"meta_keywords"`
	Sorting         *int       `json:"sorting,omitempty" db:"sorting"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy       *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy       *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// ProductReview represents product reviews
type ProductReview struct {
	ID           int        `json:"id" db:"id"`
	ProductID    int        `json:"product_id" db:"product_id"`
	MemberID     *int       `json:"member_id,omitempty" db:"member_id"`
	OrderID      *int       `json:"order_id,omitempty" db:"order_id"`
	Rating       int        `json:"rating" db:"rating"`
	Title        *string    `json:"title,omitempty" db:"title"`
	Comment      *string    `json:"comment,omitempty" db:"comment"`
	Pros         *string    `json:"pros,omitempty" db:"pros"`
	Cons         *string    `json:"cons,omitempty" db:"cons"`
	Images       *string    `json:"images,omitempty" db:"images"`
	IsActive     *bool      `json:"is_active,omitempty" db:"is_active"`
	IsApproved   *bool      `json:"is_approved,omitempty" db:"is_approved"`
	IsVerified   *bool      `json:"is_verified,omitempty" db:"is_verified"`
	HelpfulCount *int       `json:"helpful_count,omitempty" db:"helpful_count"`
	ReplyText    *string    `json:"reply_text,omitempty" db:"reply_text"`
	RepliedBy    *int       `json:"replied_by,omitempty" db:"replied_by"`
	RepliedAt    *time.Time `json:"replied_at,omitempty" db:"replied_at"`
	CreatedAt    *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// Wishlist represents member wishlist
type Wishlist struct {
	ID        int        `json:"id" db:"id"`
	MemberID  int        `json:"member_id" db:"member_id"`
	ProductID int        `json:"product_id" db:"product_id"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
}

// Cart represents shopping cart
type Cart struct {
	ID        int        `json:"id" db:"id"`
	MemberID  *int       `json:"member_id,omitempty" db:"member_id"`
	SessionID *string    `json:"session_id,omitempty" db:"session_id"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// CartItem represents cart items
type CartItem struct {
	ID        int        `json:"id" db:"id"`
	CartID    int        `json:"cart_id" db:"cart_id"`
	ProductID int        `json:"product_id" db:"product_id"`
	Quantity  int        `json:"quantity" db:"quantity"`
	Price     *float64   `json:"price,omitempty" db:"price"`
	Options   *string    `json:"options,omitempty" db:"options"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}
