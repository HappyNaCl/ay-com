package handler

import (
	"net/http"
	"strconv"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/community"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type CommunityHandler struct {
	supabaseService supabase.SupabaseServiceClient
	communityService community.CommunityServiceClient
}

func NewCommunityHandler(ss, cs *grpc.ClientConn) *CommunityHandler {
	return &CommunityHandler{
		supabaseService: supabase.NewSupabaseServiceClient(ss),
		communityService: community.NewCommunityServiceClient(cs),
	}
}

func (h *CommunityHandler) CreateCommunityCategory(c *gin.Context){
	name := c.PostForm("name")
	if name == "" {
		c.JSON(400, gin.H{"error": "name is required"})
		return
	}

	req := &community.CreateCommunityCategoryRequest{
		Name: name,
	}

	_, err := h.communityService.CreateCommunityCategory(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to create community category"})
		return
	}

	c.JSON(200, gin.H{"message": "community category created successfully"})
}

func (h *CommunityHandler) GetCommunityCategories(c *gin.Context) {
	req := &community.GetCommunityCategoriesRequest{}

	resp, err := h.communityService.GetCommunityCategories(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"data": resp.Categories,
	})
}

func (h *CommunityHandler) UpdateCommunityCategory(c *gin.Context) {
	id := c.Param("id")
	
	var formReq struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&formReq); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	name := formReq.Name

	if id == "" || name == "" {
		c.JSON(400, gin.H{"error": "id and name are required"})
		return
	}

	req := &community.UpdateCommunityCategoryRequest{
		Id:   id,
		Name: name,
	}

	_, err := h.communityService.UpdateCommunityCategory(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to update community category"})
		return
	}

	c.JSON(200, gin.H{"message": "community category updated successfully"})
}

func (h *CommunityHandler) DeleteCommunityCategory(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"error": "id is required"})
		return
	}

	req := &community.DeleteCommunityCategoryRequest{
		CategoryId: id,
	}

	_, err := h.communityService.DeleteCommunityCategory(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to delete community category"})
		return
	}

	c.JSON(200, gin.H{"message": "community category deleted successfully"})
}

func (h *CommunityHandler) GetCommunities(c *gin.Context){
	var category []string

	limitStr := c.Query("limit")
	pageStr := c.Query("page")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
		return
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
		return
	}

	query := c.Query("query")
	var queryPtr *string = nil
	if query != "" {
		queryPtr = &query
	}

	categoryId := c.Query("category")
	if categoryId != "" {
		category = append(category, categoryId)
	}

	res, err := h.communityService.GetCommunities(c.Request.Context(), &community.GetCommunitiesRequest{
		Category: category,
		Query: queryPtr,
		Limit: int64(limit),
		Page: int64(page),
		
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"communities":  res.Communities,
			"totalPages": res.TotalPages,
		},
	})
}

func (h *CommunityHandler) GetCommunityById(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"error": "id is required"})
		return
	}

	req := &community.GetCommunityByIdRequest{
		Id: id,
	}

	resp, err := h.communityService.GetCommunityById(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"data": resp.Community,
	})
}