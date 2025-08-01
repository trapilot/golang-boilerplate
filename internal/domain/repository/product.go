package repository

import (
	"context"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
)

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	GetByID(ctx context.Context, id int) (*entity.Product, error)
	GetBySKU(ctx context.Context, sku string) (*entity.Product, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Product, error)
	GetByCategory(ctx context.Context, categoryID int, options *repository.QueryOptions) ([]*entity.Product, error)
	GetByBrand(ctx context.Context, brandID int, options *repository.QueryOptions) ([]*entity.Product, error)
	Search(ctx context.Context, query string, options *repository.QueryOptions) ([]*entity.Product, error)
	GetFeatured(ctx context.Context, limit int) ([]*entity.Product, error)
	GetByPriceRange(ctx context.Context, minPrice, maxPrice float64, options *repository.QueryOptions) ([]*entity.Product, error)
	UpdateStock(ctx context.Context, productID int, quantity int) error
	GetLowStock(ctx context.Context, threshold int) ([]*entity.Product, error)
}

// ProductLanguageRepository defines the interface for product language data operations
type ProductLanguageRepository interface {
	Create(ctx context.Context, productLang *entity.ProductLanguage) error
	GetByID(ctx context.Context, id int) (*entity.ProductLanguage, error)
	GetByProductID(ctx context.Context, productID int) ([]*entity.ProductLanguage, error)
	GetByProductAndLanguage(ctx context.Context, productID int, languageCode string) (*entity.ProductLanguage, error)
	Update(ctx context.Context, productLang *entity.ProductLanguage) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.ProductLanguage, error)
}

// ProductMediaRepository defines the interface for product media data operations
type ProductMediaRepository interface {
	Create(ctx context.Context, productMedia *entity.ProductMedia) error
	GetByID(ctx context.Context, id int) (*entity.ProductMedia, error)
	GetByProductID(ctx context.Context, productID int) ([]*entity.ProductMedia, error)
	Update(ctx context.Context, productMedia *entity.ProductMedia) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.ProductMedia, error)
	GetPrimaryImage(ctx context.Context, productID int) (*entity.ProductMedia, error)
	ReorderMedia(ctx context.Context, productID int, mediaIDs []int) error
}

// ProductCategoryRepository defines the interface for product category data operations
type ProductCategoryRepository interface {
	Create(ctx context.Context, category *entity.ProductCategory) error
	GetByID(ctx context.Context, id int) (*entity.ProductCategory, error)
	GetBySlug(ctx context.Context, slug string) (*entity.ProductCategory, error)
	Update(ctx context.Context, category *entity.ProductCategory) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.ProductCategory, error)
	GetChildren(ctx context.Context, parentID int) ([]*entity.ProductCategory, error)
	GetRootCategories(ctx context.Context) ([]*entity.ProductCategory, error)
	GetCategoryTree(ctx context.Context) ([]*entity.ProductCategory, error)
}

// ProductBrandRepository defines the interface for product brand data operations
type ProductBrandRepository interface {
	Create(ctx context.Context, brand *entity.ProductBrand) error
	GetByID(ctx context.Context, id int) (*entity.ProductBrand, error)
	GetBySlug(ctx context.Context, slug string) (*entity.ProductBrand, error)
	Update(ctx context.Context, brand *entity.ProductBrand) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.ProductBrand, error)
	GetActiveBrands(ctx context.Context) ([]*entity.ProductBrand, error)
}

// ProductReviewRepository defines the interface for product review data operations
type ProductReviewRepository interface {
	Create(ctx context.Context, review *entity.ProductReview) error
	GetByID(ctx context.Context, id int) (*entity.ProductReview, error)
	GetByProductID(ctx context.Context, productID int, options *repository.QueryOptions) ([]*entity.ProductReview, error)
	GetByMemberID(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.ProductReview, error)
	Update(ctx context.Context, review *entity.ProductReview) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.ProductReview, error)
	GetAverageRating(ctx context.Context, productID int) (float64, error)
	GetRatingDistribution(ctx context.Context, productID int) (map[int]int, error)
	GetPendingReviews(ctx context.Context, options *repository.QueryOptions) ([]*entity.ProductReview, error)
	ApproveReview(ctx context.Context, reviewID int) error
	RejectReview(ctx context.Context, reviewID int) error
}

// WishlistRepository defines the interface for wishlist data operations
type WishlistRepository interface {
	Create(ctx context.Context, wishlist *entity.Wishlist) error
	GetByID(ctx context.Context, id int) (*entity.Wishlist, error)
	GetByMemberID(ctx context.Context, memberID int, options *repository.QueryOptions) ([]*entity.Wishlist, error)
	GetByMemberAndProduct(ctx context.Context, memberID, productID int) (*entity.Wishlist, error)
	Delete(ctx context.Context, id int) error
	DeleteByMemberAndProduct(ctx context.Context, memberID, productID int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Wishlist, error)
	GetWishlistCount(ctx context.Context, memberID int) (int, error)
	IsProductInWishlist(ctx context.Context, memberID, productID int) (bool, error)
}

// CartRepository defines the interface for cart data operations
type CartRepository interface {
	Create(ctx context.Context, cart *entity.Cart) error
	GetByID(ctx context.Context, id int) (*entity.Cart, error)
	GetByMemberID(ctx context.Context, memberID int) (*entity.Cart, error)
	Update(ctx context.Context, cart *entity.Cart) error
	Delete(ctx context.Context, id int) error
	ClearCart(ctx context.Context, memberID int) error
	GetActiveCart(ctx context.Context, memberID int) (*entity.Cart, error)
}

// CartItemRepository defines the interface for cart item data operations
type CartItemRepository interface {
	Create(ctx context.Context, cartItem *entity.CartItem) error
	GetByID(ctx context.Context, id int) (*entity.CartItem, error)
	GetByCartID(ctx context.Context, cartID int) ([]*entity.CartItem, error)
	GetByCartAndProduct(ctx context.Context, cartID, productID int) (*entity.CartItem, error)
	Update(ctx context.Context, cartItem *entity.CartItem) error
	Delete(ctx context.Context, id int) error
	DeleteByCartID(ctx context.Context, cartID int) error
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.CartItem, error)
	UpdateQuantity(ctx context.Context, cartItemID, quantity int) error
	GetCartTotal(ctx context.Context, cartID int) (float64, error)
	GetCartItemCount(ctx context.Context, cartID int) (int, error)
}
