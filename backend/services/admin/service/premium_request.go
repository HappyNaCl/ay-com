package service

import (
	"github.com/HappyNaCl/tpa-web/backend/services/admin/model"
	"github.com/HappyNaCl/tpa-web/backend/services/admin/types"
	amqp "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type PremiumRequestService struct {
	db       *gorm.DB
	rabbitCh *amqp.Channel
}

// HasRequestGoing implements types.PremiumRequestService.
func (ps *PremiumRequestService) HasRequestGoing(userId string) (bool, error) {
	if err := ps.db.First(&model.PremiumRequest{}, "user_id = ?", userId).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func NewPremiumRequestService(db *gorm.DB, rabbitCh *amqp.Channel) types.PremiumRequestService {
	return &PremiumRequestService{
		db:       db,
		rabbitCh: rabbitCh,
	}
}

func (ps *PremiumRequestService) CreatePremiumRequest(request *model.PremiumRequest) error {
	if err := ps.db.Create(request).Error; err != nil {
		return err
	}

	return nil
}


func (ps *PremiumRequestService) GetPremiumRequests() ([]*model.PremiumRequest, error) {
	var requests []*model.PremiumRequest
	if err := ps.db.Find(&requests).Error; err != nil {
		return nil, err
	}
	return requests, nil
}

func (ps *PremiumRequestService) ApprovePremiumRequest(requestId string) (string, error) {
	var request model.PremiumRequest
	if err := ps.db.First(&request, "id = ?", requestId).Error; err != nil {
		return "", err
	}

	request.Status = "approved"

	if err := ps.db.Save(&request).Error; err != nil {
		return "", err
	}
	return request.UserId.String(), nil
}

func (ps *PremiumRequestService) RejectPremiumRequest(requestId string) error {
	var request model.PremiumRequest
	if err := ps.db.First(&request, "id = ?", requestId).Error; err != nil {
		return err
	}

	request.Status = "rejected"
	
	if err := ps.db.Save(&request).Error; err != nil {
		return err 
	}

	return nil 
}

func (ps *PremiumRequestService) GetCommunityRequests() ([]*model.CommunityRequest, error) {
	var requests []*model.CommunityRequest
	
	if err := ps.db.Find(&requests).Error; err != nil {
		return nil, err
	}

	return requests, nil
}
	
func (ps *PremiumRequestService) CreateCommunityRequest(req *model.CommunityRequest) error {
	if err := ps.db.Create(req).Error; err != nil {
		return err
	}
	return nil
}

func (ps *PremiumRequestService) ApproveCommunityRequest(requestId string) (*model.CommunityRequest, error) {
	var request model.CommunityRequest
	if err := ps.db.First(&request, "id = ?", requestId).Error; err != nil {
		return nil, err
	}

	request.Status = "approved"

	if err := ps.db.Save(&request).Error; err != nil {
		return nil, err
	}
	return &request, nil
}

func (ps *PremiumRequestService) RejectCommunityRequest(requestId string) error {
	var request model.CommunityRequest
	if err := ps.db.First(&request, "id = ?", requestId).Error; err != nil {
		return err
	}

	request.Status = "rejected"
	
	if err := ps.db.Save(&request).Error; err != nil {
		return err 
	}

	return nil 
}