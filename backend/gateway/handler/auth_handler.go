package handler

import (
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/auth"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type AuthHandler struct {
	client auth.AuthServiceClient
}

func NewAuthClient(conn *grpc.ClientConn) *AuthHandler {
	client := auth.NewAuthServiceClient(conn)

	return &AuthHandler{client}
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
)

type RegisterRequestForm struct {
    Name            string `form:"name" binding:"required"`
    Email           string `form:"email" binding:"required,email"`
    Username        string `form:"username" binding:"required"`
    Password        string `form:"password" binding:"required"`
    ConfirmPassword string `form:"confirmPassword" binding:"required"`
	Avatar          *multipart.FileHeader `form:"avatar"`
	Banner	        *multipart.FileHeader `form:"banner"`
    DateOfBirth     int64  `form:"dateOfBirth" binding:"required"`
    Gender          string `form:"gender" binding:"required"`
    Answer          string `form:"answer" binding:"required"`
    QuestionId      int32 `form:"questionId" binding:"required"`
}

type CreateOTPRequestForm struct {
    Email string `form:"email" binding:"required,email"`
}

type VerifyOTPRequestForm struct {
    Email string `form:"email" binding:"required,email"`
    OTP string `form:"otp" binding:"required"`
}

type VerifyRecaptchaForm struct {
    Token string `form:"token" binding:"required"`
}

type LoginFormRequest struct{
    Email string `form:"email" binding:"required,email"`
    Password string `form:"password" binding:"required"`
}

type RefreshFormRequest struct{ 
    RefreshToken string `form:"refreshToken" binding:"required"`
}

type IsEmaiiExistRequest struct {
    Email string `form:"email" binding:"required,email"`
}

type GetQuestionRequest struct {
    Email string `form:"email" binding:"required,email"`
}

type VerifyAnswerRequest struct {
    Email string `form:"email" binding:"required,email"`
    Answer string `form:"answer" binding:"required"`
}

type ChangePasswordRequest struct {
    Email string `form:"email" binding:"required,email"`
    Answer string `form:"answer" binding:"required"`
    Password string `form:"password" binding:"required"`
}

func (h AuthHandler) Register(c *gin.Context) {
    var reqForm RegisterRequestForm

    if err := c.ShouldBind(&reqForm); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if reqForm.Name == "" || reqForm.Email == "" || reqForm.Username == "" || reqForm.Password == "" || reqForm.ConfirmPassword == "" || reqForm.DateOfBirth == 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrMissingFields})
        return
    }

    if len(reqForm.Name) <= 4 {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidUsername})
        return
    }

    if !isLetters(reqForm.Name) {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidName})
        return
    }

    if !isValidEmail(reqForm.Email) {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidEmail})
        return
    }

    if !isValidPassword(reqForm.Password) {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidPassword})
        return
    }

    if reqForm.Password != reqForm.ConfirmPassword {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrMismatchPassword})
        return
    }

    if reqForm.Gender != "male" && reqForm.Gender != "female" {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidGender})
        return
    }

    if !isOldEnough(time.Unix(reqForm.DateOfBirth, 0)) {
        c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidDob})
        return
    }

    var avatarBytes []byte
    var avatarContentType string
    var avatarExt string

    if reqForm.Avatar != nil {
        avatarFile, err := reqForm.Avatar.Open()
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to open avatar file"})
            return
        }
        defer avatarFile.Close()

        avatarBytes, err = io.ReadAll(avatarFile)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read avatar file"})
            return
        }

        avatarContentType = reqForm.Avatar.Header.Get("Content-Type")
        avatarExt = filepath.Ext(reqForm.Avatar.Filename)
        if avatarExt != ".jpg" && avatarExt != ".jpeg" && avatarExt != ".png" {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid avatar file extension"})
            return
        }
    }

    var bannerBytes []byte
    var bannerContentType string
    var bannerExt string

    if reqForm.Banner != nil {
        bannerFile, err := reqForm.Banner.Open()
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to open banner file"})
            return
        }
        defer bannerFile.Close()

        bannerBytes, err = io.ReadAll(bannerFile)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read banner file"})
            return
        }

        bannerContentType = reqForm.Banner.Header.Get("Content-Type")
        bannerExt = filepath.Ext(reqForm.Banner.Filename)
        if bannerExt != ".jpg" && bannerExt != ".jpeg" && bannerExt != ".png" {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid banner file extension"})
            return
        }
    }

    req := &auth.RegisterRequest{
        Name:               reqForm.Name,
        Email:              reqForm.Email,
        Username:           reqForm.Username,
        Password:           reqForm.Password,
        ConfirmPassword:    reqForm.ConfirmPassword,
        DateOfBirth:        reqForm.DateOfBirth,
        Gender:             reqForm.Gender,
        Avatar:             avatarBytes,
        AvatarContentType:  avatarContentType,
        AvatarExtension:    avatarExt,
        Banner:             bannerBytes,
        BannerContentType:  bannerContentType,
        BannerExtension:    bannerExt,
        Answer:             reqForm.Answer,
        QuestionId:         reqForm.QuestionId,
    }

    res, err := h.client.Register(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": res.Success,
        "message": res.Message,
    })
}

func (h AuthHandler) GetQuestion(c *gin.Context){
    req := &auth.QuestionRequest{}

    res, err := h.client.GetQuestion(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "success",
        "data": res.Questions,
    })
}

func (h AuthHandler) CreateOTP(c *gin.Context){
    reqForm := &CreateOTPRequestForm{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest ,gin.H{
            "error": ErrMissingFields,
        });
    }

    req := &auth.CreateOTPRequest{
        Email: reqForm.Email,
    }

    res, err := h.client.CreateOTP(c, req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    }

    c.JSON(http.StatusOK, gin.H{
        "success": res.Success,
        "message": res.Message,
    })
}

func (h AuthHandler) VerifyOTP(c *gin.Context){
    reqForm := &VerifyOTPRequestForm{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest ,gin.H{
            "error": ErrMissingFields,
        });
    }

    req := &auth.VerifyOTPRequest{
        Email: reqForm.Email,
        Otp: reqForm.OTP,
    }

    res, err := h.client.VerifyOTP(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": res.Success,
        "message": res.Message, 
    })
}

func (h AuthHandler) VerifyRecaptcha(c *gin.Context){
    reqForm := &VerifyRecaptchaForm{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest ,gin.H{
            "error": ErrMissingFields,
        });
    }

    req := &auth.VerifyRecaptchaRequest{
        Message: reqForm.Token,
    }

    res, err := h.client.VerifyRecaptcha(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
    }

    c.JSON(http.StatusOK, gin.H{
        "success": res.Success,
    })
}

func (h AuthHandler) Login(c *gin.Context){
    reqForm := &LoginFormRequest{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest ,gin.H{
            "error": ErrMissingFields,
        });
    }

    req := &auth.LoginRequest{
        Email: reqForm.Email,
        Password: reqForm.Password,
    }

    res, err := h.client.Login(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    zap.L().Sugar().Infof("%s", os.Getenv("APP_DOMAIN"))
    c.SetCookie("refresh_token", res.RefreshToken, 3600*24*7, "/", os.Getenv("APP_DOMAIN"), false, true)
    c.JSON(http.StatusOK, gin.H{
        "status": res.Status,
        "accessToken": res.AccessToken,
    })
}

func (h AuthHandler) Refresh(c *gin.Context){
    refreshToken, err := c.Cookie("refresh_token")
    if err != nil && strings.Contains(err.Error(), "http: named cookie not present") {
        c.JSON(http.StatusOK, gin.H{"error": "No tokens"})
        return
    }

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

    req := &auth.RefreshRequest{
        RefreshToken: refreshToken,
    }

    res, err := h.client.Refresh(c, req)
    if err != nil && strings.Contains(err.Error(), "refresh token expired") {
        c.SetCookie("refresh_token", "", -1, "/", os.Getenv("APP_DOMAIN"), false, true)
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is expired"})
        return
    }


    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.SetCookie("refresh_token", res.RefreshToken, 3600*24*7, "/", os.Getenv("APP_DOMAIN"), false, true)
    c.JSON(http.StatusOK, gin.H{
        "status": res.Status,
        "accessToken": res.AccessToken,
    })
}

func (h AuthHandler) CheckMe(c *gin.Context){
    id := c.GetString("sub")
    username := c.GetString("username")
    role := c.GetString("role")
    email := c.GetString("email")

    c.JSON(http.StatusOK, gin.H{
        "id": id,
        "username": username,
        "role": role,
        "email": email,
    })
}

func (h AuthHandler) IsEmailExist(c *gin.Context){
    reqForm := &IsEmaiiExistRequest{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest ,gin.H{
            "error": ErrMissingFields,
        });
        return
    }

    req := &auth.IsEmailExistRequest{
        Email: reqForm.Email,
    }

    res, err := h.client.IsEmailExist(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": res.Exist,
    })
}

func (h AuthHandler) GetQuestionByEmail(c *gin.Context){
    reqForm := &GetQuestionRequest{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest ,gin.H{
            "error": ErrMissingFields,
        });
    }

    req := &auth.GetQuesitonByEmailRequest{
        Email: reqForm.Email,
    }

    res, err := h.client.GetQuestionByEmail(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": "success",
        "data": res.Question,
    })
}

func (h AuthHandler) VerifyAnswer(c *gin.Context){
    reqForm := &VerifyAnswerRequest{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": ErrMissingFields,
        })
    }

    req := &auth.VerifyAnswerRequest{
        Email: reqForm.Email,
        Answer: reqForm.Answer,
    }

    res, err := h.client.VerifyAnswer(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": res.Success,
        "message": res.Message,
    })
}

func (h AuthHandler) ChangePassword(c *gin.Context){
    reqForm := &ChangePasswordRequest{}

    if err := c.ShouldBind(reqForm); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": ErrMissingFields,
        })
    }

    req := &auth.ChangePasswordRequest{
        Email: reqForm.Email,
        Answer: reqForm.Answer,
        Password: reqForm.Password,
    }

    res, err := h.client.ChangePassword(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": res.Success,
        "message": res.Message,
    })
}

func (h AuthHandler) Logout(c *gin.Context){
    email := c.GetString("email")
    req := &auth.LogoutRequest{
        Email: email,
    }

    res, err := h.client.Logout(c, req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.SetCookie("refresh_token", "", -1, "/", os.Getenv("APP_DOMAIN"), false, true)
    c.JSON(http.StatusOK, gin.H{
        "status": res.Status,
    })
}


func (h *AuthHandler) BanUser(c *gin.Context) {
	email := c.PostForm("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}
	_, err := h.client.BanUser(c.Request.Context(), &auth.BanUserRequest{
		Email: email,
	})

    if err != nil {
        zap.L().Sugar().Errorf("Failed to ban user: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to ban user"})
        return 
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "User banned successfully",
    })
}

func (h *AuthHandler) UnbanUser(c *gin.Context) {
    email := c.PostForm("email")
    if email == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }
    _, err := h.client.UnbanUser(c.Request.Context(), &auth.UnbanUserRequest{
        Email: email,
    })

    if err != nil {
        zap.L().Sugar().Errorf("Failed to unban user: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unban user"})
        return 
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "User unbanned successfully",
    })
}

func (h *AuthHandler) GetAllCredential(c *gin.Context) {
    res, err := h.client.GetAllCredentials(c.Request.Context(), &auth.GetAllCredentialsRequest{})
    if err != nil {
        zap.L().Sugar().Errorf("Failed to get all credentials: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get all credentials"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data": res.Credentials,
    })
}

func (h *AuthHandler) DeactivateAccount(c *gin.Context) {
    email := c.GetString("email")
    if email == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Email is required"})
        return
    }

    _, err := h.client.DeactivateAccount(c.Request.Context(), &auth.DeactivateAccountRequest{
        Email: email,
    })

    if err != nil {
        zap.L().Sugar().Errorf("Failed to deactivate account: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to deactivate account"})
        return 
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Account deactivated successfully",
    })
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