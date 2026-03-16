package handler

import (
	"context"
	"encoding/json"

	"github.com/HappyNaCl/tpa-web/backend/services/admin/factory"
	"github.com/HappyNaCl/tpa-web/backend/services/admin/types"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/admin"
	"github.com/google/uuid"
	"github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
)

type AdminGrpcHandler struct {
	premiumService types.PremiumRequestService
	reportService types.UserReportService
	rabbitCh *amqp091.Channel

	admin.UnimplementedAdminServiceServer
}

func NewAdminGrpcHandler(grpc *grpc.Server, rabbitCh *amqp091.Channel, premiumService types.PremiumRequestService, reportService types.UserReportService) {
	grpcHandler := &AdminGrpcHandler{
		premiumService: premiumService,
		reportService: reportService,
		rabbitCh: rabbitCh,
	}

	admin.RegisterAdminServiceServer(grpc, grpcHandler)
}

func (h* AdminGrpcHandler) CreatePremiumRequest(
	ctx context.Context,
	req *admin.CreatePremiumRequestRequest,
) (*admin.CreatePremiumRequestResponse, error) {
	userUuid, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}


	factory := factory.NewPremiumRequestFactory()
	premiumRequest, err := factory.CreatePremiumRequest(
		userUuid,
		req.Reason,
		req.PhotoUrl,
		req.IdentityCard,
	)
	
	if err != nil {
		return nil, err
	}

	err = h.premiumService.CreatePremiumRequest(premiumRequest)
	if err != nil {
		return nil, err
	}

	return &admin.CreatePremiumRequestResponse{
		PremiumRequest: &admin.PremiumRequest{
			Id:                 premiumRequest.Id.String(),
			UserId:             premiumRequest.UserId.String(),
			Reason:             premiumRequest.Reason,
			PhotoUrl:           premiumRequest.PhotoUrl,
			IdentityCard: 		premiumRequest.IdentityCardNumber,
		},
	}, nil
}

func (h *AdminGrpcHandler) HasRequestGoing(
	ctx context.Context,
	req *admin.HasRequestGoingRequest,
) (*admin.HasRequestGoingResponse, error) {
	hasRequest, err := h.premiumService.HasRequestGoing(req.UserId)
	if err != nil {
		return nil, err
	}

	return &admin.HasRequestGoingResponse{
		Status: hasRequest,
	}, nil
}

func (h *AdminGrpcHandler) CreateUserReport(
	ctx context.Context,
	req *admin.CreateUserReportRequest,
) (*admin.CreateUserReportResponse, error) {
	userUuid, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	reporterUuid, err := uuid.Parse(req.ReporterId)
	if err != nil {
		return nil, err
	}

	factory := factory.NewUserReportFactory()

	userReport := factory.Create(
		reporterUuid,
		userUuid,
		req.Reason,
	)

	err = h.reportService.CreateUserReport(userReport)
	if err != nil {
		return nil, err
	}

	return &admin.CreateUserReportResponse{
		UserReport: &admin.UserReport{
			Id:       userReport.Id.String(),
			UserId:   userReport.UserId.String(),
			ReporterId: userReport.ReporterId.String(),
			Reason:   userReport.Reason,
		},
	}, nil
}

func (h *AdminGrpcHandler) GetUserReports(
	ctx context.Context,
	req *admin.GetUserReportsRequest,
) (*admin.GetUserReportsResponse, error) {
	reports, err := h.reportService.GetUserReports()
	if err != nil {
		return nil, err
	}

	var grpcReports []*admin.UserReport
	for _, report := range reports {
		grpcReport := &admin.UserReport{
			Id:         report.Id.String(),
			UserId:     report.UserId.String(),
			ReporterId: report.ReporterId.String(),
			Reason:     report.Reason,
			Status:  	report.Status,
		}
		grpcReports = append(grpcReports, grpcReport)
	}

	return &admin.GetUserReportsResponse{
		UserReports: grpcReports,
	}, nil
}

func (h *AdminGrpcHandler) ApproveUserReport(
	ctx context.Context,
	req *admin.ApproveUserReportRequest,
) (*admin.ApproveUserReportResponse, error) {
	err := h.reportService.ApproveUserReport(req.ReportId)
	if err != nil {
		return nil, err
	}

	var repMessage types.UserReportMessage

	repMessage.Email = req.ReporterEmail
	repMessage.Username = req.ReporterName
	repMessage.ReportID = req.ReportId
	repMessage.ReportedName = req.ReportedName
	repMessage.ReportedReason = req.Reason

	jsonMessage, err := json.Marshal(repMessage)
	if err != nil {
		return nil, err
	}

	h.rabbitCh.Publish(
		"",
		"user_reports",
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body: []byte(jsonMessage),
		},
	)

	return &admin.ApproveUserReportResponse{
		Message: "success",
	}, nil
}

func (h *AdminGrpcHandler) RejectUserReport(
	ctx context.Context,
	req *admin.RejectUserReportRequest,
) (*admin.RejectUserReportResponse, error) {
	err := h.reportService.RejectUserReport(req.ReportId)
	if err != nil {
		return nil, err
	}

	return &admin.RejectUserReportResponse{
		Message: "success",
	}, nil
}

func (h *AdminGrpcHandler) GetPremiumRequests(ctx context.Context, req *admin.GetPremiumRequestsRequest) (*admin.GetPremiumRequestsResponse, error) {
	premiumRequests, err := h.premiumService.GetPremiumRequests()
	if err != nil {
		return nil, err
	}

	var grpcPremiumRequests []*admin.PremiumRequest
	for _, premiumRequest := range premiumRequests {
		grpcPremiumRequest := &admin.PremiumRequest{
			Id:                 premiumRequest.Id.String(),
			UserId:             premiumRequest.UserId.String(),
			Reason:             premiumRequest.Reason,
			PhotoUrl:           premiumRequest.PhotoUrl,
			IdentityCard:       premiumRequest.IdentityCardNumber,
			Status:             premiumRequest.Status,
		}
		grpcPremiumRequests = append(grpcPremiumRequests, grpcPremiumRequest)
	}

	return &admin.GetPremiumRequestsResponse{
		PremiumRequests: grpcPremiumRequests,
	}, nil
}

func (h *AdminGrpcHandler) ApprovePremiumRequest(ctx context.Context, req *admin.ApprovePremiumRequestRequest) (*admin.ApprovePremiumRequestResponse, error) {
	userId, err := h.premiumService.ApprovePremiumRequest(req.Id)
	if err != nil {
		return nil, err
	}

	return &admin.ApprovePremiumRequestResponse{
		UserId: userId,
	}, nil
}

func (h *AdminGrpcHandler) RejectPremiumRequest(ctx context.Context, req *admin.RejectPremiumRequestRequest) (*admin.RejectPremiumRequestResponse, error) {
	err := h.premiumService.RejectPremiumRequest(req.Id)
	if err != nil {
		return nil, err
	}

	return &admin.RejectPremiumRequestResponse{
		Message: "success",
	}, nil
}

func (h *AdminGrpcHandler) SendNewsletter(
	ctx context.Context,
	req *admin.SendNewsletterRequest,
) (*admin.SendNewsletterResponse, error) {
	var message types.UserNewsletterMessage
	message.Email = req.Emails
	message.Message = req.Content

	jsonMessage, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}

	err = h.rabbitCh.Publish(
		"",
		"user_newsletter",
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body: []byte(jsonMessage),
		},
	)

	if err != nil {
		return nil, err
	}

	return &admin.SendNewsletterResponse{
		Message: "success",
	}, nil
}

func (h *AdminGrpcHandler) GetCommunityRequests(ctx context.Context, req *admin.GetCommunityRequestsRequest) (*admin.GetCommunityRequestsResponse, error) {
	communityRequests, err := h.premiumService.GetCommunityRequests()
	if err != nil {
		return nil, err
	}

	var grpcCommunityRequests []*admin.CommunityRequest
	for _, communityRequest := range communityRequests {
		grpcCommunityRequest := &admin.CommunityRequest{
			Id:          communityRequest.Id.String(),
			Name:        communityRequest.Name,
			LogoUrl:     communityRequest.LogoUrl,
			Description: communityRequest.Description,
			BannerUrl:   communityRequest.BannerUrl,
			Rules:       communityRequest.Rules,
			CategoryId:  communityRequest.CategoryId.String(),
			Status:    	 communityRequest.Status,
		}
		grpcCommunityRequests = append(grpcCommunityRequests, grpcCommunityRequest)
	}

	return &admin.GetCommunityRequestsResponse{
		CommunityRequests: grpcCommunityRequests,
	}, nil
}

func (h *AdminGrpcHandler) CreateCommunityRequest(
	ctx context.Context,
	req *admin.CreateCommunityRequestRequest,
) (*admin.CreateCommunityRequestResponse, error) {
	factory := factory.NewCommunityRequestFactory()

	uuid, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, err
	}

	communityRequest, err := factory.CreateCommunityRequest(
		uuid,
		req.Name,
		req.LogoUrl,
		req.Description,
		req.BannerUrl,
		req.Rules,
		req.CategoryId,
	)

	if err != nil {
		return nil, err
	}

	err = h.premiumService.CreateCommunityRequest(communityRequest)
	if err != nil {
		return nil, err
	}

	return &admin.CreateCommunityRequestResponse{
		Message: "success",
	}, nil
}

func (h *AdminGrpcHandler) ApproveCommunityRequest(
	ctx context.Context,
	req *admin.ApproveCommunityRequestRequest,
) (*admin.ApproveCommunityRequestResponse, error) {
	communityRequest, err := h.premiumService.ApproveCommunityRequest(req.Id)
	if err != nil {
		return nil, err
	}

	return &admin.ApproveCommunityRequestResponse{
		CommunityRequest: &admin.CommunityRequest{
			Id:          communityRequest.Id.String(),
			Name:        communityRequest.Name,
			LogoUrl:     communityRequest.LogoUrl,
			Description: communityRequest.Description,
			BannerUrl:   communityRequest.BannerUrl,
			Rules:       communityRequest.Rules,
			CategoryId:  communityRequest.CategoryId.String(),
		},
	}, nil
}

func (h *AdminGrpcHandler) RejectCommunityRequest(
	ctx context.Context,
	req *admin.RejectCommunityRequestRequest,
) (*admin.RejectCommunityRequestResponse, error) {
	err := h.premiumService.RejectCommunityRequest(req.Id)
	if err != nil {
		return nil, err
	}

	return &admin.RejectCommunityRequestResponse{
		Message: "success",
	}, nil
}