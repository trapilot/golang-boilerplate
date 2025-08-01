package http

import (
	"net/http"

	"go-web-app/pkg/errors"
	"go-web-app/pkg/i18n"
	"go-web-app/pkg/logger"
	"go-web-app/pkg/state"
	"go-web-app/pkg/validation"

	"github.com/gin-gonic/gin"
)

// Response represents a standard API response
type Response struct {
	Success  bool        `json:"success"`
	Metadata Metadata    `json:"metadata"`
	Data     interface{} `json:"data,omitempty"`  // Use omitempty to exclude if nil
	Error    *ErrorInfo  `json:"error,omitempty"` // Use omitempty to exclude if nil
}

// ErrorInfo represents error information in API responses
type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// PaginationMetadata holds pagination details.
type PaginationMetadata struct {
	Page         int `json:"page"`
	PerPage      int `json:"perPage"`
	TotalRecords int `json:"totalRecords"`
	TotalPages   int `json:"totalPages"`
}

// Metadata holds general response metadata.
type Metadata struct {
	RequestID        string              `json:"requestId"`
	RequestPath      string              `json:"path"`
	RequestLang      string              `json:"language"`
	RequestTZ        string              `json:"timezone"`
	RequestTS        int64               `json:"timestamp"`
	Version          string              `json:"version"`
	AvailableSearch  []string            `json:"availableSearch,omitempty"`
	AvailableOrderBy []string            `json:"availableOrderBy,omitempty"`
	Pagination       *PaginationMetadata `json:"pagination,omitempty"` // Optional pagination info
}

// buildMetadata creates a Metadata struct for the response.
func buildMetadata(c *gin.Context, pagination *PaginationMetadata) Metadata {
	req := state.GetRequestInfo(c.Request.Context())

	return Metadata{
		RequestID:   req.RequestID,
		RequestPath: req.RequestPath,
		RequestLang: req.Language,
		RequestTZ:   req.Timezone,
		RequestTS:   req.Timestamp,
		Version:     req.Version,
		Pagination:  pagination,
	}
}

// Handler wraps common HTTP handler functionality
type Handler struct {
	logger     logger.Logger
	validator  *validation.Validator
	translator *i18n.Translator
}

// NewHandler creates a new HTTP handler
func NewHandler(logger logger.Logger, validator *validation.Validator, translator *i18n.Translator) *Handler {
	return &Handler{
		logger:     logger,
		validator:  validator,
		translator: translator,
	}
}

// BindJSON binds JSON request body to a struct with validation
func (h *Handler) BindJSON(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		return errors.NewValidationError("Invalid JSON format")
	}

	// Validate the struct using our custom validator
	if h.validator != nil {
		if err := h.validator.ValidateStruct(obj); err != nil {
			return err
		}
	}

	return nil
}

// BindQuery binds query parameters to a struct with validation
func (h *Handler) BindQuery(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindQuery(obj); err != nil {
		return errors.NewValidationError("Invalid query parameters")
	}

	// Validate the struct using our custom validator
	if h.validator != nil {
		if err := h.validator.ValidateStruct(obj); err != nil {
			return err
		}
	}

	return nil
}

// BindURI binds URI parameters to a struct with validation
func (h *Handler) BindURI(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindUri(obj); err != nil {
		return errors.NewValidationError("Invalid URI parameters")
	}

	// Validate the struct using our custom validator
	if h.validator != nil {
		if err := h.validator.ValidateStruct(obj); err != nil {
			return err
		}
	}

	return nil
}

// ValidateStruct validates a struct using the validator
func (h *Handler) ValidateStruct(obj interface{}) error {
	if h.validator == nil {
		return nil
	}
	return h.validator.ValidateStruct(obj)
}

// Success sends a successful response
func (h *Handler) SendData(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success:  true,
		Metadata: buildMetadata(c, nil),
		Data:     data,
	})
}

// SendList sends a success response with a list of JSON objects.
func SendList(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success:  true,
		Metadata: buildMetadata(c, nil),
		Data:     data,
	})
}

// SendPagination sends a success response with a list of JSON objects and pagination metadata.
func SendPagination(c *gin.Context, data interface{}, pagination *PaginationMetadata) {
	c.JSON(http.StatusOK, Response{
		Success:  true,
		Metadata: buildMetadata(c, pagination),
		Data:     data,
	})
}

// Error sends an error response
func (h *Handler) SendError(c *gin.Context, err error) {
	var statusCode int
	var errorInfo *ErrorInfo

	if appErr, ok := errors.IsAppError(err); ok {
		statusCode = appErr.StatusCode
		errorInfo = &ErrorInfo{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		}
	} else if ve, ok := errors.IsValidationError(err); ok {
		statusCode = http.StatusUnprocessableEntity
		errorInfo = &ErrorInfo{
			Code:    "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: make(map[string]interface{}),
		}
		for field, fieldErrors := range *ve {
			errorInfo.Details[string(field)] = fieldErrors
		}
	} else {
		statusCode = http.StatusInternalServerError
		errorInfo = &ErrorInfo{
			Code:    "INTERNAL_ERROR",
			Message: "An internal error occurred",
		}
	}

	// Log the error
	h.logger.WithError(err).Error("HTTP error occurred")

	c.JSON(statusCode, &Response{
		Success:  false,
		Metadata: buildMetadata(c, nil),
		Error:    errorInfo,
	})
}

// SendNotFound sends a 404 Not Found error response.
func (h *Handler) SendNotFound(c *gin.Context, message string) {
	h.SendError(c, errors.NewNotFoundError(message))
}

// SendUnauthorized sends a 401 Unauthorized error response.
func (h *Handler) SendUnauthorized(c *gin.Context, message string) {
	h.SendError(c, errors.NewAuthError(message))
}

// SendBadRequest sends a 400 Bad Request error response.
func (h *Handler) SendBadRequest(c *gin.Context, message string) {
	h.SendError(c, errors.NewBadRequestError(message))
}

// SendInvalidRequest sends a 400 Bad Request error response.
func (h *Handler) SendInvalidRequest(c *gin.Context, message string) {
	h.SendError(c, errors.NewValidationError(message))
}

// SendBadRequest sends a 400 Bad Request error response.
func (h *Handler) SendForbidden(c *gin.Context, message string) {
	h.SendError(c, errors.NewForbiddenError(message))
}

// SendConflict sends a 409 Conflict error response.
func (h *Handler) SendConflict(c *gin.Context, message string) {
	h.SendError(c, errors.NewConflictError(message))
}
