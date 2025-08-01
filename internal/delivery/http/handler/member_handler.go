package handler

import (
	"strconv"

	"go-web-app/internal/domain/entity"
	"go-web-app/internal/domain/service"
	"go-web-app/pkg/http"

	"github.com/gin-gonic/gin"
)

type MemberHandler struct {
	http.Handler
	memberService *service.MemberService
}

// NewMemberHandler creates a new member handler
func NewMemberHandler(memberService *service.MemberService) *MemberHandler {
	return &MemberHandler{
		memberService: memberService,
	}
}

// CreateMemberRequest represents the request for creating a member
type CreateMemberRequest struct {
	UserID     int    `json:"user_id" validate:"required"`
	MemberCode string `json:"member_code"`
	TierID     int    `json:"tier_id"`
}

// UpdateMemberRequest represents the request for updating a member
type UpdateMemberRequest struct {
	TierID int    `json:"tier_id"`
	Status string `json:"status"`
}

// AddPointsRequest represents the request for adding points
type AddPointsRequest struct {
	Points      int    `json:"points" validate:"required,min=1"`
	Type        string `json:"type" validate:"required"`
	Description string `json:"description"`
	Reference   string `json:"reference"`
}

// UsePointsRequest represents the request for using points
type UsePointsRequest struct {
	Points      int    `json:"points" validate:"required,min=1"`
	Type        string `json:"type" validate:"required"`
	Description string `json:"description"`
	Reference   string `json:"reference"`
}

// CreateMember handles member creation
func (h *MemberHandler) CreateMember(c *gin.Context) {
	var req CreateMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.SendBadRequest(c, "Invalid request body")
		return
	}

	if err := h.ValidateStruct(req); err != nil {
		h.SendError(c, err)
		return
	}

	ctx := c.Request.Context()
	member := &entity.Member{
		ID: req.UserID,
	}

	err := h.memberService.CreateMember(ctx, member)
	if err != nil {
		h.SendBadRequest(c, err.Error())
		return
	}

	h.SendData(c, member)
}

// GetMember handles getting a member by ID
func (h *MemberHandler) GetMember(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.SendBadRequest(c, "Invalid member ID")
		return
	}

	ctx := c.Request.Context()

	member, err := h.memberService.GetMemberByID(ctx, id)
	if err != nil {
		h.SendNotFound(c, err.Error())
		return
	}

	h.SendData(c, member)
}
