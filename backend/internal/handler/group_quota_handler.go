package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// GroupQuotaHandler exposes sanitized upstream quota summaries to ordinary
// users. Account identifiers and upstream error details are intentionally kept
// inside the service layer.
type GroupQuotaHandler struct {
	quotaService *service.GroupQuotaService
}

func NewGroupQuotaHandler(quotaService *service.GroupQuotaService) *GroupQuotaHandler {
	return &GroupQuotaHandler{quotaService: quotaService}
}

// List returns quota summaries for groups available to the current user.
// GET /api/v1/groups/quotas
func (h *GroupQuotaHandler) List(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	if h == nil || h.quotaService == nil {
		response.Success(c, []service.GroupQuotaSummary{})
		return
	}

	groups, err := h.quotaService.ListForUser(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	for i := range groups {
		// Localize only the group label. The quota payload itself is language
		// neutral and contains no sensitive account metadata.
		groups[i].GroupName = groups[i].I18n.LocalizeName(c.GetHeader("Accept-Language"), groups[i].GroupName)
		groups[i].I18n = nil
	}
	response.Success(c, groups)
}
