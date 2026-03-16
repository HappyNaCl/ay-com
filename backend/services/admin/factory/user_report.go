package factory

import (
	"github.com/HappyNaCl/tpa-web/backend/services/admin/model"
	"github.com/google/uuid"
)

type UserReportFactory struct{}

func NewUserReportFactory() *UserReportFactory {
	return &UserReportFactory{}
}

func (f *UserReportFactory) Create(reporterId, userId uuid.UUID, reason string) *model.UserReport {
	return &model.UserReport{
		Id:         uuid.New(),
		ReporterId: reporterId,
		UserId:     userId,
		Reason:     reason,
		Status:     "pending",
	}
}