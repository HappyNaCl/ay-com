package types

type UserReportMessage struct {
	Email       string `json:"email"`
	Username 	string `json:"username"`
	ReportID   	string `json:"reportId"`
	ReportedName string `json:"reportedName"`
	ReportedReason string `json:"reportedReason"`
}