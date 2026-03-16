package types

import "github.com/HappyNaCl/tpa-web/backend/services/admin/model"

type PremiumRequestService interface {
	CreatePremiumRequest(request *model.PremiumRequest) error
	HasRequestGoing(userId string) (bool, error)
	GetPremiumRequests() ([]*model.PremiumRequest, error)
	RejectPremiumRequest(requestId string) error 
	ApprovePremiumRequest(requestId string) (string, error) 
	CreateCommunityRequest(req *model.CommunityRequest) error
	GetCommunityRequests() ([]*model.CommunityRequest, error) 
	RejectCommunityRequest(requestId string) error
	ApproveCommunityRequest(requestId string) (*model.CommunityRequest, error)
}

type UserReportService interface {
	CreateUserReport(report *model.UserReport) error
	GetUserReports() ([]*model.UserReport, error)
	ApproveUserReport(reportId string) error 
	RejectUserReport(reportId string) error
}

type UserReportMessage struct {
	Email       string `json:"email"`
	Username 	string `json:"username"`
	ReportID   	string `json:"reportId"`
	ReportedName string `json:"reportedName"`
	ReportedReason string `json:"reportedReason"`
}

type UserNewsletterMessage struct {
	Email   []string 	`json:"email"`
	Message string 		`json:"message"`
}