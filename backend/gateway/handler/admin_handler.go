package handler

import (
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/admin"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/auth"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/community"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type PremiumRequestRequest struct {
	UserId string `json:"userId"`
	Reason string `json:"reason" form:"reason" binding:"required"`
	NationalCard string `json:"nationalCard" form:"nationalCard" binding:"required"`
	Photo *multipart.FileHeader `form:"photo"`
}

type CommunityRequest struct {
	Name string `form:"name" binding:"required"`
	Logo *multipart.FileHeader `form:"logo" binding:"required"`
	Banner *multipart.FileHeader `form:"banner" binding:"required"`
	CategoryId string `form:"category" binding:"required"`
	Description string `form:"description" binding:"required"`
	Rules string `form:"rules" binding:"required"`
}

type AdminHandler struct {
	adminService admin.AdminServiceClient
	userService users.UserServiceClient
	authService auth.AuthServiceClient
	communityService community.CommunityServiceClient
	supabaseService supabase.SupabaseServiceClient
}

func NewAdminHandler(conn *grpc.ClientConn, sc *grpc.ClientConn, uc *grpc.ClientConn, ac *grpc.ClientConn, cc *grpc.ClientConn) *AdminHandler {
	return &AdminHandler{
		adminService: admin.NewAdminServiceClient(conn),
		userService: users.NewUserServiceClient(uc),
		authService: auth.NewAuthServiceClient(ac),
		supabaseService: supabase.NewSupabaseServiceClient(sc),
		communityService: community.NewCommunityServiceClient(cc),
	}
}

func (h *AdminHandler) CreateCommunityRequest(c *gin.Context) {
	var req CommunityRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	var logoBytes []byte
	var logoContentType string
	var logoExt string

	if req.Logo != nil {
		logoFile, err := req.Logo.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to open avatar file"})
			return
		}
		defer logoFile.Close()

		logoBytes, err = io.ReadAll(logoFile)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read avatar file"})
			return
		}

		logoContentType = req.Logo.Header.Get("Content-Type")
		logoExt = filepath.Ext(req.Logo.Filename)
		if logoExt != ".jpg" && logoExt != ".jpeg" && logoExt != ".png" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid avatar file extension"})
			return
		}
	}else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Photo is required"})
		return
	}


	var bannerBytes []byte
	var bannerContentType string
	var bannerExt string

	if req.Banner != nil {
		photoFile, err := req.Banner.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to open avatar file"})
			return
		}
		defer photoFile.Close()

		bannerBytes, err = io.ReadAll(photoFile)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read avatar file"})
			return
		}

		bannerContentType = req.Banner.Header.Get("Content-Type")
		bannerExt = filepath.Ext(req.Banner.Filename)
		if bannerExt != ".jpg" && bannerExt != ".jpeg" && bannerExt != ".png" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid avatar file extension"})
			return
		}
	}else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Photo is required"})
		return
	}

	requestId := uuid.New().String()
	res, err := h.supabaseService.UploadImage(c.Request.Context(), &supabase.UploadImageRequest{
		FileData: logoBytes,
		FileName: "logo" + logoExt,
		ContentType: logoContentType,
		FolderPath: "community_request/" + requestId, 
	})	
	if err != nil {
		zap.L().Sugar().Debugf("Failed to upload logo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload logo"})
		return
	}

	logoUrl := res.PublicUrl
	res, err = h.supabaseService.UploadImage(c.Request.Context(), &supabase.UploadImageRequest{
		FileData: bannerBytes,
		FileName: "banner" + bannerExt,
		ContentType: bannerContentType,
		FolderPath: "community_request/" + requestId,
	})
	if err != nil {
		zap.L().Sugar().Debugf("Failed to upload banner: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner"})
		return
	}
	
	bannerUrl := res.PublicUrl
	communityRequest := &admin.CreateCommunityRequestRequest{
		Id: requestId,
		Name: req.Name,
		LogoUrl: logoUrl,
		BannerUrl: bannerUrl,
		CategoryId: req.CategoryId,
		Description: req.Description,
		Rules: req.Rules,	
	}

	_, err = h.adminService.CreateCommunityRequest(c.Request.Context(), communityRequest)
	if err != nil {
		zap.L().Sugar().Errorf("Failed to create community request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create community request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Community request created successfully",
	})
}

func (h *AdminHandler) CreatePremiumRequest(c *gin.Context) {
	userId := c.GetString("sub")

	var req PremiumRequestRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request data",
		})
		return
	}


	if req.Reason == "" || req.NationalCard == "" {
		c.JSON(400, gin.H{
			"error": "Reason and National Card are required",
		})
		return
	}

	var photoBytes []byte
	var photoContentType string
	var photoExt string

	if req.Photo != nil {
		photoFile, err := req.Photo.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to open avatar file"})
			return
		}
		defer photoFile.Close()

		photoBytes, err = io.ReadAll(photoFile)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read avatar file"})
			return
		}

		photoContentType = req.Photo.Header.Get("Content-Type")
		photoExt = filepath.Ext(req.Photo.Filename)
		if photoExt != ".jpg" && photoExt != ".jpeg" && photoExt != ".png" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid avatar file extension"})
			return
		}
	}else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Photo is required"})
		return
	}
	
	res, err := h.supabaseService.UploadImage(c.Request.Context(), &supabase.UploadImageRequest{
		FileData: photoBytes,
		FileName: "premium_request_" + userId + photoExt,
		ContentType: photoContentType,
		FolderPath: "premiumRequests",
	})	

	if err != nil {
		zap.L()	.Sugar().Debugf("Failed to upload photo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload photo"})
		return
	}

	premiumRequest := &admin.CreatePremiumRequestRequest{
		UserId: userId,
		Reason: req.Reason,
		PhotoUrl: res.PublicUrl,
		IdentityCard: req.NationalCard,
	}

	_, err = h.adminService.CreatePremiumRequest(c.Request.Context(), premiumRequest)
	if err != nil {
		zap.L().Sugar().Errorf("Failed to create premium request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create premium request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Premium request created successfully",
	})
}

func (h *AdminHandler) HasRequestGoing(c *gin.Context) {
	userId := c.GetString("sub")

	res, err := h.adminService.HasRequestGoing(c.Request.Context(), &admin.HasRequestGoingRequest{
		UserId: userId,
	})
	if err != nil {
		zap.L().Sugar().Errorf("Failed to check if user has a request going: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check request status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": res.Status,
	})
}

// CreateUserReport godoc
// @Summary Create a user report
// @Description Create a report for a user
// @Tags Admin
// @Accept json
// @Produce json
// @Param targetId body string true "Target User ID"
// @Param reason body string true "Reason for reporting"
// @Success 200 {object} types.SuccessResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /admin/user/report [post]
func (h *AdminHandler) CreateUserReport(c *gin.Context) {
	userId := c.GetString("sub")
	var req struct {
		TargetId string `json:"targetId" form:"targetId" binding:"required"`
		Reason string `json:"reason" form:"reason" binding:"required"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	if req.TargetId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Reporter ID is required"})
		return
	}

	if req.Reason == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Reason is required"})
		return
	}

	reportReq := &admin.CreateUserReportRequest{
		UserId: req.TargetId,
		Reason: req.Reason,
		ReporterId: userId,
	}

	_, err := h.adminService.CreateUserReport(c.Request.Context(), reportReq)
	if err != nil {
		zap.L().Sugar().Errorf("Failed to create user report: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User report created successfully",
	})
}

// GetUserReports godoc
// @Summary Get user reports
// @Description Get all user reports
// @Tags Admin
// @Produce json
// @Success 200 {object} types.SuccessResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /admin/user/reports [get]
func (h *AdminHandler) GetUserReports(c *gin.Context) {
	res, err := h.adminService.GetUserReports(c.Request.Context(), &admin.GetUserReportsRequest{})
	if err != nil {
		zap.L().Sugar().Errorf("Failed to get user reports: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user reports"})
		return
	}

	if len(res.UserReports) == 0 {
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{}})
		return
	}

	idSet := make(map[string]struct{})
	for _, report := range res.UserReports {
		idSet[report.ReporterId] = struct{}{}
		idSet[report.UserId] = struct{}{}
	}

	var ids []string
	for id := range idSet {
		ids = append(ids, id)
	}

	userRes, err := h.userService.GetMiniProfiles(c.Request.Context(), &users.GetMiniProfilesRequest{
		Ids: ids,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get user profiles: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user profiles"})
		return
	}

	var userMap = make(map[string]string, 0)
	for _, user := range userRes.Profiles {
		userMap[user.Id] = user.Username
	}

	var resReports []gin.H
	for _, report := range res.UserReports {
		resReports = append(resReports, gin.H{
			"id": report.Id,
			"userId": report.UserId,
			"reporterId": report.ReporterId,
			"reporterUsername": userMap[report.ReporterId],
			"userUsername": userMap[report.UserId],
			"reason": report.Reason,
			"status": report.Status,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data": resReports,
	})
}

// ApproveUserReport godoc
// @Summary Approve a user report
// @Description Approve a user report and ban the reported user
// @Tags Admin
// @Accept json
// @Produce json
// @Param reportId path string true "Report ID"
// @Param reporterId formData string true "Reporter User ID"
// @Param reportedId formData string true "Reported User ID"	
// @Param reason formData string true "Reason for approving the report"
// @Success 200 {object} types.SuccessResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /admin/user/report/{reportId}/approve [post]
func (h *AdminHandler) ApproveUserReport(c *gin.Context) {
	reportId := c.Param("reportId")
	reporterId := c.PostForm("reporterId")
	reportedId := c.PostForm("reportedId")
	
	if reportId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Report ID is required"})
		return
	}
	if reporterId == "" || reportedId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Reporter ID and Reported ID are required"})
		return
	}

	reporterInfo, err := h.userService.GetUserInfo(c.Request.Context(), &users.GetUserInfoRequest{
		Id: reporterId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get reporter info: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get reporter info"})
		return
	}

	reportedInfo, err := h.userService.GetUserInfo(c.Request.Context(), &users.GetUserInfoRequest{
		Id: reportedId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get reported user info: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get reported user info"})
		return
	}

	_, err = h.adminService.ApproveUserReport(c.Request.Context(), &admin.ApproveUserReportRequest{
		ReportId: reportId,
		ReporterEmail: reporterInfo.Email,
		ReporterName: reporterInfo.Username,
		ReportedName: reportedInfo.Username,
		Reason: c.PostForm("reason"),
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to approve user report: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve user report"})
		return
	}

	_, err = h.authService.BanUser(c.Request.Context(), &auth.BanUserRequest{
		Email: reportedInfo.Email,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to ban user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to ban user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User report approved successfully",
	})
}

func (h *AdminHandler) RejectUserReport(c *gin.Context) {
	reportId := c.Param("reportId")
	if reportId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Report ID is required"})
		return
	}

	_, err := h.adminService.RejectUserReport(c.Request.Context(), &admin.RejectUserReportRequest{
		ReportId: reportId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to reject user report: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject user report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User report rejected successfully",
	})
}

func (h *AdminHandler) GetPremiumRequests(c *gin.Context) {
	res, err := h.adminService.GetPremiumRequests(c.Request.Context(), &admin.GetPremiumRequestsRequest{})
	if err != nil {
		zap.L().Sugar().Errorf("Failed to get premium requests: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get premium requests"})
		return
	}

	if len(res.PremiumRequests) == 0 {
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{}})
		return
	}

	idSet := make(map[string]struct{})
	for _, request := range res.PremiumRequests {
		idSet[request.UserId] = struct{}{}
	}

	var ids []string
	for id := range idSet {
		ids = append(ids, id)
	}

	userRes, err := h.userService.GetMiniProfiles(c.Request.Context(), &users.GetMiniProfilesRequest{
		Ids: ids,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get user profiles: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user profiles"})
		return
	}

	var userMap = make(map[string]string, 0)
	for _, user := range userRes.Profiles {
		userMap[user.Id] = user.Username
	}

	var resRequests []gin.H
	for _, request := range res.PremiumRequests {
		resRequests = append(resRequests, gin.H{
			"id": request.Id,
			"userId": request.UserId,
			"username": userMap[request.UserId],
			"reason": request.Reason,
			"photoUrl": request.PhotoUrl,
			"status": request.Status,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data": resRequests,
	})
}

func (h *AdminHandler) ApprovePremiumRequest(c *gin.Context){
	requestId := c.Param("requestId")
	if requestId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request ID is required"})
		return
	}

	res, err := h.adminService.ApprovePremiumRequest(c.Request.Context(), &admin.ApprovePremiumRequestRequest{
		Id: requestId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to approve premium request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve premium request"})
		return
	}

	_, err = h.userService.UpdatePremiumStatus(c.Request.Context(), &users.UpdatePremiumStatusRequest{
		UserId: res.UserId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to update user premium status: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user premium status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Premium request approved successfully",
	})
}

func (h *AdminHandler) RejectPremiumRequest(c *gin.Context){
	requestId := c.Param("requestId")
	if requestId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request ID is required"})
		return
	}

	_, err := h.adminService.RejectPremiumRequest(c.Request.Context(), &admin.RejectPremiumRequestRequest{
		Id: requestId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to reject premium request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject premium request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Premium request rejected successfully",
	})
}

func (h *AdminHandler) SendNewsletter(c *gin.Context) {
	message := c.PostForm("message")

	if message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Message is required"})
		return
	}

	emailRes, err := h.userService.GetNewsletterSubscriber(c.Request.Context(), &users.GetNewsletterSubscriberRequest{})
	if err != nil {
		zap.L().Sugar().Errorf("Failed to get newsletter subscribers: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get newsletter subscribers"})
		return
	}

	if len(emailRes.Emails) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "No subscribers found"})
		return
	}

	_, err = h.adminService.SendNewsletter(c.Request.Context(), &admin.SendNewsletterRequest{
		Content: message,
		Emails: emailRes.Emails,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to send newsletter: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send newsletter"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Newsletter sent successfully",
	})
}

func (h *AdminHandler) GetCommunityRequests(c *gin.Context){
	res, err := h.adminService.GetCommunityRequests(c.Request.Context(), &admin.GetCommunityRequestsRequest{})
	if err != nil {
		zap.L().Sugar().Errorf("Failed to get community requests: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get community requests"})
		return
	}

	if len(res.CommunityRequests) == 0 {
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": res.CommunityRequests,
	})
}

func (h *AdminHandler) ApproveCommunityRequest(c *gin.Context) {
	requestId := c.Param("requestId")
	if requestId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request ID is required"})
		return
	}

	res, err := h.adminService.ApproveCommunityRequest(c.Request.Context(), &admin.ApproveCommunityRequestRequest{
		Id: requestId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to approve community request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve community request"})
		return
	}

	_, err = h.communityService.CreateCommunity(c.Request.Context(), &community.CreateCommunityRequest{
		Community : &community.Community{
			Name:        res.CommunityRequest.Name,
			LogoUrl:     res.CommunityRequest.LogoUrl,		
			BannerUrl:   res.CommunityRequest.BannerUrl,
			Description: res.CommunityRequest.Description,
			Rules:       res.CommunityRequest.Rules,
			CategoryId:  res.CommunityRequest.CategoryId,
		},
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create community"})
		zap.L().Sugar().Errorf("Failed to create community: %v", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Community request approved successfully",
	})
}

func (h *AdminHandler) RejectCommunityRequest(c *gin.Context) {
	requestId := c.Param("requestId")
	if requestId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request ID is required"})
		return
	}

	_, err := h.adminService.RejectCommunityRequest(c.Request.Context(), &admin.RejectCommunityRequestRequest{
		Id: requestId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to reject community request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject community request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Community request rejected successfully",
	})
}