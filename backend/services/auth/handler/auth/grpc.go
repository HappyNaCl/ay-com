package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"
	"unicode"

	"github.com/HappyNaCl/tpa-web/backend/services/auth/types"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthGrpcHandler struct {
	authService types.AuthService
	questionService types.QuestionService
	otpService types.OTPService

	auth.UnimplementedAuthServiceServer
}

type VerifyRequest struct {
	Token string `json:"token"`
}

type RecaptchaResponse struct {
	Success     bool     `json:"success"`
	Score       float64  `json:"score"`
	Action      string   `json:"action"`
	ChallengeTS string   `json:"challenge_ts"`
	Hostname    string   `json:"hostname"`
	ErrorCodes  []string `json:"error-codes"`
}

func NewAuthGrpcHandler(grpc *grpc.Server, authService types.AuthService, questionService types.QuestionService, otpService types.OTPService) {
	grpcHandler := &AuthGrpcHandler{
		authService: authService,
		questionService: questionService,
		otpService: otpService,
	}

	auth.RegisterAuthServiceServer(grpc, grpcHandler)
}

var (
	ErrMissingFields = "Missing required fields"
	ErrInvalidName = "Invalid name format"
	ErrInvalidEmail   = "Invalid email format"
	ErrInvalidUsername = "Invalid username format"
	ErrInvalidPassword = "Invalid password format"
	ErrInvalidGender = "Gender must be male or female"
	ErrInvalidDob = "You must be at least 13 years old"
	ErrMismatchPassword = "Password and Confirm Password do not match"
	ErrUserAlreadyExists = "User already exists"
	ErrInternalServerError = "Internal server error"
	ErrInvalidAvatarExtension = "Invalid avatar extension"
	ErrInvalidBannerExtension = "Invalid banner extension"
)

func (h *AuthGrpcHandler) DeactivateAccount(ctx context.Context, req *auth.DeactivateAccountRequest) (*auth.DeactivateAccountResponse, error) {
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	err := h.authService.DeactivateAccount(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.DeactivateAccountResponse{
		Success: true,
		Message: "Account deactivated successfully",
	}, nil
}

func (h *AuthGrpcHandler) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.RegisterResponse, error) {
	if req.Name == "" || req.Email == "" || req.Username == "" || req.Password == "" || req.ConfirmPassword == "" || req.DateOfBirth == 0 {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	if len(req.Name) <= 4 {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidUsername)
	}

	if !isLetters(req.Name) {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidName)
	}

	if !isValidEmail(req.Email) {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidEmail)
	}

	if !isValidPassword(req.Password) {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidPassword)
	}

	if req.Password != req.ConfirmPassword {
		return nil, status.Errorf(codes.InvalidArgument, ErrMismatchPassword)
	}

	if req.Gender != "male" && req.Gender != "female" {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidGender)
	}

	if !isOldEnough(time.Unix(req.DateOfBirth, 0)) {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidDob)
	}

	res, err := h.authService.Register(ctx, req)

	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	var message string
	if res {
		message = "User registered successfully"
	} else {
		message = "Something went wrong"
	}

	return &auth.RegisterResponse{
		Success: res,
		Message: message,
	}, nil
}

func (h* AuthGrpcHandler) GetQuestion(ctx context.Context, req *auth.QuestionRequest) (*auth.QuestionResponse, error){
	questions, err := h.questionService.GetQuestion(ctx, req)
	if err != nil {
		return nil, err
	}

	var questionResponse []*auth.Question
	
	for _, q := range questions {
		questionResponse = append(questionResponse, &auth.Question{
			Id:       q.Id,
			Question: q.Question,
		})
	}
	
	return &auth.QuestionResponse{
		Questions: questionResponse,
	}, nil
}

func (h* AuthGrpcHandler) CreateOTP(ctx context.Context, req *auth.CreateOTPRequest) (*auth.CreateOTPResponse, error) {
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}
	
	err := h.otpService.CreateOTP(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.CreateOTPResponse{
		Success: true,
		Message: "Email with OTP sent successfully",
	}, nil
}

func (h* AuthGrpcHandler) VerifyOTP(ctx context.Context, req *auth.VerifyOTPRequest) (*auth.VerifyOTPResponse, error) {
	if req.Otp == "" || req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	res, err := h.otpService.VerifyOTP(ctx, req.Otp, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.VerifyOTPResponse{
		Success: res,
		Message: "OTP verified successfully",
	}, nil
}

func (h* AuthGrpcHandler) VerifyRecaptcha(ctx context.Context, req *auth.VerifyRecaptchaRequest) (*auth.VerifyRecaptchaResponse, error){
	if req.Message == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	siteKey := os.Getenv("CAPTCHA_SITE_KEY")
	captchaSecret := os.Getenv("CAPTCHA_SECRET_KEY")
	siteUrl := os.Getenv("CAPTCHA_VERIFY_URL")

	if siteKey == "" || captchaSecret == "" || siteUrl == ""{
		return nil, status.Errorf(codes.InvalidArgument, "CAPTCHA_SITE_KEY or CAPTCHA_SECRET_KEY or CAPTCHA_VERIFY_URL is missing in .env")
	}
	
	data := url.Values{}
	data.Set("secret", captchaSecret)
	data.Set("response", req.Message)

	resp, err := http.PostForm(siteUrl, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send POST request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var recaptchaResp RecaptchaResponse
	if err := json.Unmarshal(body, &recaptchaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &auth.VerifyRecaptchaResponse{
		Success: recaptchaResp.Success ,
	}, nil
}

func (h* AuthGrpcHandler) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	refreshToken, jwtToken, err := h.authService.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.LoginResponse{
		RefreshToken: refreshToken,
		AccessToken:     jwtToken,
	}, nil
}

func (h* AuthGrpcHandler) Refresh(ctx context.Context, req *auth.RefreshRequest) (*auth.RefreshResponse, error) {
	if req.RefreshToken == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	refreshToken, jwtToken, err := h.authService.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.RefreshResponse{
		RefreshToken: refreshToken,
		AccessToken:     jwtToken,
	}, nil
}

func (h* AuthGrpcHandler) IsEmailExist(ctx context.Context, req *auth.IsEmailExistRequest) (*auth.IsEmailExistResponse, error) {
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	res, err := h.authService.IsEmailExist(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.IsEmailExistResponse{
		Exist: res,
	}, nil
}

func (h* AuthGrpcHandler) GetQuestionByEmail(ctx context.Context, req *auth.GetQuesitonByEmailRequest) (*auth.GetQuestionByEmailResponse, error) {
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	question, err := h.questionService.GetQuestionByEmail(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.GetQuestionByEmailResponse{
		Question: &auth.Question{
			Id:       int32(question.ID),
			Question: question.Question,
		},
	}, nil
}

func (h* AuthGrpcHandler) VerifyAnswer(ctx context.Context, req *auth.VerifyAnswerRequest) (*auth.VerifyAnswerResponse, error) {
	if req.Email == "" || req.Answer == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	res, err := h.authService.VerifyAnswer(ctx, req.Email, req.Answer)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.VerifyAnswerResponse{
		Success: res,
	}, nil
}

func (h* AuthGrpcHandler) ChangePassword(ctx context.Context, req *auth.ChangePasswordRequest) (*auth.ChangePasswordResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	if !isValidPassword(req.Password) {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidPassword)
	}

	err := h.authService.ChangePassword(ctx, req.Email, req.Password, req.Answer)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.ChangePasswordResponse{
		Success: true,
		Message: "Password changed successfully",
	}, nil
}

func (h* AuthGrpcHandler) Logout(ctx context.Context, req *auth.LogoutRequest) (*auth.LogoutResponse, error) {
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	err := h.authService.Logout(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.LogoutResponse{
		Status: true,
	}, nil
}

func (h* AuthGrpcHandler) UpdatePassword(ctx context.Context, req* auth.UpdatePasswordRequest) (*auth.UpdatePasswordResponse, error) {
	if req.Password == "" || req.NewPassword == "" || req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	if !isValidPassword(req.NewPassword) {
		return nil, status.Errorf(codes.InvalidArgument, ErrInvalidPassword)
	}

	err := h.authService.UpdatePassword(ctx, req.Email, req.Password, req.NewPassword)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.UpdatePasswordResponse{
		Success: true,
		Message: "Password updated successfully",
	}, nil
}

func (h* AuthGrpcHandler) BanUser(ctx context.Context, req *auth.BanUserRequest) (*auth.BanUserResponse, error) {
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	err := h.authService.BanUser(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.BanUserResponse{
		Success: true,
		Message: "User banned successfully",
	}, nil
}

func (h* AuthGrpcHandler) UnbanUser(ctx context.Context, req *auth.UnbanUserRequest) (*auth.UnbanUserResponse, error) {
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, ErrMissingFields)
	}

	err := h.authService.UnbanUser(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &auth.UnbanUserResponse{
		Success: true,
		Message: "User unbanned successfully",
	}, nil
}

func (h* AuthGrpcHandler) GetAllCredentials(ctx context.Context, req *auth.GetAllCredentialsRequest) (*auth.GetAllCredentialsResponse, error) {
	credentials, err := h.authService.GetAllCredential(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	var response []*auth.Credential
	for _, cred := range credentials {
		response = append(response, &auth.Credential{
			Email:     cred.Email,
		})
	}
	return &auth.GetAllCredentialsResponse{
		Credentials: response,
	}, nil
}

func isValidEmail(email string) bool {
	const regex = `^[a-zA-Z0-9._]+@[a-zA-Z]+\.com$`
	return regexp.MustCompile(regex).MatchString(email)
}

func isOldEnough(dob time.Time) bool {
    age := time.Since(dob)
	const minAge = 13
	const daysInYear = 365
	const hoursInDay = 24
    return age >= minAge * daysInYear * hoursInDay * time.Hour
}

func isValidPassword(password string) bool {
	const minLength = 8
	const maxLength = 20
	specialCharFlag := false
	upperCaseFlag := false
	numberFlag := false

	if len(password) < minLength || len(password) > maxLength {
		return false
	}

	for _, r := range password {
		if unicode.IsUpper(r) {
			upperCaseFlag = true
		}
		if unicode.IsDigit(r) {
			numberFlag = true
		}
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			specialCharFlag = true
		}
	}

	return specialCharFlag && upperCaseFlag && numberFlag
}

func isLetters(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && r != ' ' {
			return false
		}
	}
	return true
}