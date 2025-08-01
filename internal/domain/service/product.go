package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
	"go-web-app/pkg/utils"
)

var (
	ErrProductNotFound      = errors.New("product not found")
	ErrProductAlreadyExists = errors.New("product already exists")
	ErrInvalidSKU           = errors.New("invalid SKU format")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrCategoryNotFound     = errors.New("category not found")
	ErrBrandNotFound        = errors.New("brand not found")
	ErrInvalidPrice         = errors.New("invalid price")
	ErrCartNotFound         = errors.New("cart not found")
	ErrCartItemNotFound     = errors.New("cart item not found")
	ErrWishlistExists       = errors.New("product already in wishlist")
)

// ProductService provides business logic for product operations
type ProductService struct {
	productRepo       repository.BaseRepository[entity.Product]
	productLangRepo   repository.BaseRepository[entity.ProductLanguage]
	productMediaRepo  repository.BaseRepository[entity.ProductMedia]
	categoryRepo      repository.BaseRepository[entity.ProductCategory]
	brandRepo         repository.BaseRepository[entity.ProductBrand]
	reviewRepo        repository.BaseRepository[entity.ProductReview]
	wishlistRepo      repository.BaseRepository[entity.Wishlist]
	cartRepo          repository.BaseRepository[entity.Cart]
	cartItemRepo      repository.BaseRepository[entity.CartItem]
	lowStockThreshold int
	maxReviewLength   int
	defaultLanguage   string
}

// NewProductService creates a new product service instance
func NewProductService(
	productRepo repository.BaseRepository[entity.Product],
	productLangRepo repository.BaseRepository[entity.ProductLanguage],
	productMediaRepo repository.BaseRepository[entity.ProductMedia],
	categoryRepo repository.BaseRepository[entity.ProductCategory],
	brandRepo repository.BaseRepository[entity.ProductBrand],
	reviewRepo repository.BaseRepository[entity.ProductReview],
	wishlistRepo repository.BaseRepository[entity.Wishlist],
	cartRepo repository.BaseRepository[entity.Cart],
	cartItemRepo repository.BaseRepository[entity.CartItem],
) *ProductService {
	return &ProductService{
		productRepo:       productRepo,
		productLangRepo:   productLangRepo,
		productMediaRepo:  productMediaRepo,
		categoryRepo:      categoryRepo,
		brandRepo:         brandRepo,
		reviewRepo:        reviewRepo,
		wishlistRepo:      wishlistRepo,
		cartRepo:          cartRepo,
		cartItemRepo:      cartItemRepo,
		lowStockThreshold: 10,
		maxReviewLength:   1000,
		defaultLanguage:   "en",
	}
}

// CreateProduct creates a new product with validation
func (s *ProductService) CreateProduct(ctx context.Context, product *entity.Product) error {
	// Validate required fields
	if product.Name == nil || *product.Name == "" {
		return errors.New("product name is required")
	}
	if product.SKU == nil || *product.SKU == "" {
		return errors.New("product SKU is required")
	}
	if product.Price != nil && *product.Price < 0 {
		return ErrInvalidPrice
	}

	// Check if SKU already exists
	existing, err := s.productRepo.GetByField(ctx, "SKU", *product.SKU)
	if err != nil {
		return err
	}
	if existing != nil {
		return ErrProductAlreadyExists
	}

	// Validate category if provided
	if product.CategoryID != nil {
		category, err := s.categoryRepo.GetByID(ctx, *product.CategoryID)
		if err != nil || category == nil {
			return ErrCategoryNotFound
		}
	}

	// Validate brand if provided
	if product.BrandID != nil {
		brand, err := s.brandRepo.GetByID(ctx, *product.BrandID)
		if err != nil || brand == nil {
			return ErrBrandNotFound
		}
	}

	// Set default values
	now := time.Now()
	product.CreatedAt = &now
	product.UpdatedAt = &now
	if product.IsActive == nil {
		active := true
		product.IsActive = &active
	}
	if product.Stock == nil {
		stock := 0
		product.Stock = &stock
	}

	// Generate slug if not provided
	if product.Slug == nil || *product.Slug == "" {
		product.Slug = utils.StringPtr(s.generateSlug(*product.Name))
	}

	return s.productRepo.Create(ctx, product)
}

// GetProductByID retrieves a product by ID with related data
func (s *ProductService) GetProductByID(ctx context.Context, id int, languageCode string) (*entity.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}

	return product, nil
}

// UpdateProduct updates product information
func (s *ProductService) UpdateProduct(ctx context.Context, product *entity.Product) error {
	existing, err := s.productRepo.GetByID(ctx, product.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrProductNotFound
	}

	// Validate price if provided
	if product.Price != nil && *product.Price < 0 {
		return ErrInvalidPrice
	}

	// Update timestamp
	now := time.Now()
	product.UpdatedAt = &now

	return s.productRepo.Update(ctx, product.ID, product)
}

// UpdateStock updates product stock quantity
func (s *ProductService) UpdateStock(ctx context.Context, productID int, quantity int) error {
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return err
	}
	if product == nil {
		return ErrProductNotFound
	}

	currentStock := 0
	if product.Stock != nil {
		currentStock = *product.Stock
	}

	newStock := currentStock + quantity
	if newStock < 0 {
		return ErrInsufficientStock
	}

	return s.productRepo.Update(ctx, productID, &entity.Product{
		Stock: &newStock,
	})
}

// SearchProducts searches for products with filters
func (s *ProductService) SearchProducts(ctx context.Context, query string, filters map[string]interface{}, options *repository.QueryOptions) ([]*entity.Product, error) {
	// If specific filters are provided, use them
	if categoryID, ok := filters["category_id"].(int); ok {
		return s.productRepo.FindAll(ctx, &repository.QueryOptions{
			Filters: []repository.Filter{
				repository.Eq("CategoryID", categoryID),
			},
		})
	}
	if brandID, ok := filters["brand_id"].(int); ok {
		return s.productRepo.FindAll(ctx, &repository.QueryOptions{
			Filters: []repository.Filter{
				repository.Eq("BrandID", brandID),
			},
		})
	}
	if minPrice, ok := filters["min_price"].(float64); ok {
		if maxPrice, ok := filters["max_price"].(float64); ok {
			return s.productRepo.FindAll(ctx, &repository.QueryOptions{
				Filters: []repository.Filter{
					repository.Gte("Price", minPrice),
					repository.Lte("Price", maxPrice),
				},
			})
		}
	}

	// Default to text search
	if query != "" {
		return s.productRepo.FindAll(ctx, &repository.QueryOptions{
			Filters: []repository.Filter{
				repository.Like("Name", query),
			},
		})
	}

	return s.productRepo.FindAll(ctx, options)
}

// AddToCart adds a product to member's cart
func (s *ProductService) AddToCart(ctx context.Context, memberID, productID, quantity int) error {
	// Validate product exists and has sufficient stock
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return err
	}
	if product == nil {
		return ErrProductNotFound
	}

	if product.Stock != nil && *product.Stock < quantity {
		return ErrInsufficientStock
	}

	// Get or create cart for member
	cart, err := s.cartRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
	if err != nil || cart == nil {
		// Create new cart
		cart = &entity.Cart{
			MemberID:  &memberID,
			CreatedAt: utils.TimePtr(time.Now()),
			UpdatedAt: utils.TimePtr(time.Now()),
		}
		err = s.cartRepo.Create(ctx, cart)
		if err != nil {
			return err
		}
	}

	// Check if item already exists in cart
	existingItem, _ := s.cartItemRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("CartID", cart.ID),
			repository.Eq("ProductID", productID),
		},
	})
	if existingItem != nil {
		// Update quantity
		newQuantity := existingItem.Quantity + quantity
		if product.Stock != nil && *product.Stock < newQuantity {
			return ErrInsufficientStock
		}
		existingItem.Quantity = newQuantity
		existingItem.UpdatedAt = utils.TimePtr(time.Now())
		return s.cartItemRepo.Update(ctx, existingItem.ID, existingItem)
	}

	// Add new item to cart
	cartItem := &entity.CartItem{
		CartID:    cart.ID,
		ProductID: productID,
		Quantity:  quantity,
		Price:     product.Price,
		CreatedAt: utils.TimePtr(time.Now()),
		UpdatedAt: utils.TimePtr(time.Now()),
	}

	return s.cartItemRepo.Create(ctx, cartItem)
}

// RemoveFromCart removes a product from member's cart
func (s *ProductService) RemoveFromCart(ctx context.Context, memberID, productID int) error {
	cart, err := s.cartRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
	if err != nil || cart == nil {
		return ErrCartNotFound
	}

	cartItem, err := s.cartItemRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("CartID", cart.ID),
			repository.Eq("ProductID", productID),
		},
	})
	if err != nil || cartItem == nil {
		return ErrCartItemNotFound
	}

	return s.cartItemRepo.Delete(ctx, cartItem.ID)
}

// UpdateCartItemQuantity updates the quantity of a cart item
func (s *ProductService) UpdateCartItemQuantity(ctx context.Context, memberID, productID, quantity int) error {
	if quantity <= 0 {
		return s.RemoveFromCart(ctx, memberID, productID)
	}

	cart, err := s.cartRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
	if err != nil || cart == nil {
		return ErrCartNotFound
	}

	cartItem, err := s.cartItemRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("CartID", cart.ID),
			repository.Eq("ProductID", productID),
		},
	})
	if err != nil || cartItem == nil {
		return ErrCartItemNotFound
	}

	// Check stock availability
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return err
	}
	if product.Stock != nil && *product.Stock < quantity {
		return ErrInsufficientStock
	}

	return s.cartItemRepo.Update(ctx, cartItem.ID, &entity.CartItem{
		Quantity: quantity,
		Price:    product.Price,
	})
}

// GetCart retrieves member's cart with items
func (s *ProductService) GetCart(ctx context.Context, memberID int) (*entity.Cart, []*entity.CartItem, error) {
	cart, err := s.cartRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
	if err != nil {
		return nil, nil, err
	}
	if cart == nil {
		return nil, nil, ErrCartNotFound
	}

	items, err := s.cartItemRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("CartID", cart.ID),
		},
	})
	if err != nil {
		return cart, nil, err
	}

	return cart, items, nil
}

// ClearCart removes all items from member's cart
func (s *ProductService) ClearCart(ctx context.Context, memberID int) error {
	cart, err := s.cartRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
	if err != nil || cart == nil {
		return ErrCartNotFound
	}

	return s.cartItemRepo.Clear(ctx, []repository.Filter{
		repository.Eq("CartID", cart.ID),
	})
}

// AddToWishlist adds a product to member's wishlist
func (s *ProductService) AddToWishlist(ctx context.Context, memberID, productID int) error {
	// Check if product exists
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return err
	}
	if product == nil {
		return ErrProductNotFound
	}

	// Check if already in wishlist
	existing, _ := s.wishlistRepo.FindOne(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
			repository.Eq("ProductID", productID),
		},
	})
	if existing != nil {
		return ErrWishlistExists
	}

	wishlist := &entity.Wishlist{
		MemberID:  memberID,
		ProductID: productID,
		CreatedAt: utils.TimePtr(time.Now()),
	}

	return s.wishlistRepo.Create(ctx, wishlist)
}

// RemoveFromWishlist removes a product from member's wishlist
func (s *ProductService) RemoveFromWishlist(ctx context.Context, memberID, productID int) error {
	return s.wishlistRepo.Clear(ctx, []repository.Filter{
		repository.Eq("MemberID", memberID),
		repository.Eq("ProductID", productID),
	})
}

// GetWishlist retrieves member's wishlist
func (s *ProductService) GetWishlist(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.Wishlist, error) {
	return s.wishlistRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("MemberID", memberID),
		},
	})
}

// CreateReview creates a product review
func (s *ProductService) CreateReview(ctx context.Context, review *entity.ProductReview) error {
	// Validate required fields
	if review.ProductID == 0 || review.MemberID == nil {
		return errors.New("product ID and member ID are required")
	}
	if review.Rating < 1 || review.Rating > 5 {
		return errors.New("rating must be between 1 and 5")
	}
	if review.Comment != nil && len(*review.Comment) > s.maxReviewLength {
		return errors.New("review comment too long")
	}

	// Check if product exists
	product, err := s.productRepo.GetByID(ctx, review.ProductID)
	if err != nil {
		return err
	}
	if product == nil {
		return ErrProductNotFound
	}

	// Set default values
	now := time.Now()
	review.CreatedAt = &now
	review.UpdatedAt = &now
	if review.IsApproved == nil {
		approved := false // Reviews need approval by default
		review.IsApproved = &approved
	}

	return s.reviewRepo.Create(ctx, review)
}

// GetProductReviews retrieves reviews for a product
func (s *ProductService) GetProductReviews(ctx context.Context, productID int) ([]*entity.ProductReview, error) {
	return s.reviewRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("ProductID", productID),
		},
	})
}

/*
// GetProductRating gets average rating and distribution for a product
func (s *ProductService) GetProductRating(ctx context.Context, productID int) (float64, map[int]int, error) {
	avgRating, err := s.reviewRepo.GetAverageRating(ctx, productID)
	if err != nil {
		return 0, nil, err
	}

	distribution, err := s.reviewRepo.GetRatingDistribution(ctx, productID)
	if err != nil {
		return avgRating, nil, err
	}

	return avgRating, distribution, nil
}

// GetLowStockProducts retrieves products with low stock
func (s *ProductService) GetLowStockProducts(ctx context.Context) ([]*entity.Product, error) {
	return s.productRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Lte("Stock", s.lowStockThreshold),
		},
	})
}
*/

// GetFeaturedProducts retrieves featured products
func (s *ProductService) GetFeaturedProducts(ctx context.Context, limit int) ([]*entity.Product, error) {
	return s.productRepo.FindAll(ctx, &repository.QueryOptions{
		Filters: []repository.Filter{
			repository.Eq("IsFeatured", true),
		},
		Pagination: &repository.Pagination{
			PageSize: limit,
		},
	})
}

// generateSlug generates a URL-friendly slug from product name
func (s *ProductService) generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove special characters (basic implementation)
	slug = strings.ReplaceAll(slug, "'", "")
	slug = strings.ReplaceAll(slug, "\"", "")
	return slug
}

// CreateCategory creates a new product category
func (s *ProductService) CreateCategory(ctx context.Context, category *entity.ProductCategory) error {
	if category.Name == nil {
		return errors.New("category name is required")
	}

	// Generate slug if not provided
	if category.Slug == nil {
		category.Slug = utils.StringPtr(s.generateSlug(*category.Name))
	}

	// Set default values
	now := time.Now()
	category.CreatedAt = utils.TimePtr(now)
	category.UpdatedAt = utils.TimePtr(now)
	if category.IsActive == nil {
		active := true
		category.IsActive = utils.BoolPtr(active)
	}

	return s.categoryRepo.Create(ctx, category)
}

// CreateBrand creates a new product brand
func (s *ProductService) CreateBrand(ctx context.Context, brand *entity.ProductBrand) error {
	if brand.Name == nil {
		return errors.New("brand name is required")
	}

	// Generate slug if not provided
	if brand.Slug == nil {
		brand.Slug = utils.StringPtr(s.generateSlug(*brand.Name))
	}

	// Set default values
	now := time.Now()
	brand.CreatedAt = &now
	brand.UpdatedAt = &now
	if brand.IsActive == nil {
		active := true
		brand.IsActive = &active
	}

	return s.brandRepo.Create(ctx, brand)
}
