package service

import (
	"github.com/HappyNaCl/tpa-web/backend/services/admin/model"
	"github.com/HappyNaCl/tpa-web/backend/services/admin/types"
	amqp "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type UserReportService struct {
	db       *gorm.DB
	rabbitCh *amqp.Channel
}

// CreateUserReport implements types.UserReportService.
func (u *UserReportService) CreateUserReport(report *model.UserReport) error {
	if err := u.db.Create(report).Error; err != nil {
		return err
	}

	return nil
}

func (u *UserReportService) GetUserReports() ([]*model.UserReport, error) {
	var reports []*model.UserReport
	if err := u.db.Find(&reports).Error; err != nil {
		return nil, err
	}

	return reports, nil
}

func (u *UserReportService) ApproveUserReport(reportId string) error {
	var report model.UserReport
	if err := u.db.First(&report, "id = ?", reportId).Error; err != nil {
		return err
	}

	report.Status = "approved"
	if err := u.db.Save(&report).Error; err != nil {
		return err
	}

	return nil
}

func (u *UserReportService) RejectUserReport(reportId string) error {
	var report model.UserReport
	if err := u.db.First(&report, "id = ?", reportId).Error; err != nil {
		return err
	}

	report.Status = "rejected"
	if err := u.db.Save(&report).Error; err != nil {
		return err
	}

	return nil
}

func NewUserReportService(db *gorm.DB, rabbitCh *amqp.Channel) types.UserReportService {
	return &UserReportService{
		db:       db,
		rabbitCh: rabbitCh,
	}
}
