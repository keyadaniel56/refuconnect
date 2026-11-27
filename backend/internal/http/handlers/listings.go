package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/keyadaniel56/refuconnect/backend/internal/http/dto"
	"github.com/keyadaniel56/refuconnect/backend/pkg/response"
)

type ListingsHandler struct{}

func NewListingsHandler() *ListingsHandler { return &ListingsHandler{} }

func (h *ListingsHandler) ListServices(c *gin.Context) {
	var q dto.ListQuery
	_ = c.ShouldBindQuery(&q)
	response.OK(c, http.StatusOK, []interface{}{}, dto.Pagination{Page: defaultPage(q.Page), PageSize: defaultPageSize(q.PageSize), Total: 0})
}

func (h *ListingsHandler) GetService(c *gin.Context) {
	response.OK(c, http.StatusNotImplemented, gin.H{"id": c.Param("id"), "message": "Service detail scaffolded"}, nil)
}

func (h *ListingsHandler) ListOpportunities(c *gin.Context) {
	var q dto.ListQuery
	_ = c.ShouldBindQuery(&q)
	response.OK(c, http.StatusOK, []interface{}{}, dto.Pagination{Page: defaultPage(q.Page), PageSize: defaultPageSize(q.PageSize), Total: 0})
}

func (h *ListingsHandler) GetOpportunity(c *gin.Context) {
	response.OK(c, http.StatusNotImplemented, gin.H{"id": c.Param("id"), "message": "Opportunity detail scaffolded"}, nil)
}

func (h *ListingsHandler) ListEducation(c *gin.Context) {
	var q dto.ListQuery
	_ = c.ShouldBindQuery(&q)
	response.OK(c, http.StatusOK, []interface{}{}, dto.Pagination{Page: defaultPage(q.Page), PageSize: defaultPageSize(q.PageSize), Total: 0})
}

func (h *ListingsHandler) GetEducation(c *gin.Context) {
	response.OK(c, http.StatusNotImplemented, gin.H{"id": c.Param("id"), "message": "Education detail scaffolded"}, nil)
}

func defaultPage(p int) int {
	if p <= 0 {
		return 1
	}
	return p
}

func defaultPageSize(s int) int {
	if s <= 0 {
		return 20
	}
	if s > 100 {
		return 100
	}
	return s
}
