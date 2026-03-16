package handler

import (
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/auth"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type UserHandler struct {
	userClient users.UserServiceClient
	authClient auth.AuthServiceClient
}

type UpdateUserRequest struct {
	Username   			*string `form:"username" json:"username"`
	Name       			*string `form:"name" json:"name"`
	Gender 	   			*string `form:"gender" json:"gender"`
	CurrentPassword 	*string `form:"currentPassword" json:"currentPassword"`
	NewPassword 		*string `form:"newPassword" json:"newPassword"`
	ConfirmPassword 	*string `form:"confirmPassword" json:"confirmPassword"`
	Avatar     			*multipart.FileHeader `form:"avatar"`
	Banner     			*multipart.FileHeader `form:"banner"`
}

func NewUserHandler(uconn *grpc.ClientConn, aconn *grpc.ClientConn) *UserHandler {
	return &UserHandler{
		userClient: users.NewUserServiceClient(uconn),
		authClient: auth.NewAuthServiceClient(aconn),
	}
}

func (h UserHandler) GetMiniProfile(c *gin.Context) {
	id := c.GetString("sub")

	req := &users.GetMiniProfileRequest{
		Id: id,
	}

	res, err := h.userClient.GetMiniProfile(c, req)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "success",
		"data":    gin.H{
			"username": res.Profile.Username,
			"name": res.Profile.Name,
			"avatarUrl": res.Profile.AvatarUrl,
			"isVerified": res.Profile.IsVerified,
		},
	})
}

func (h UserHandler) GetProfile(c *gin.Context) {
	userId := c.GetString("sub")
	targetId := c.Param("id")
	req := &users.GetProfileRequest{
		TargetId: targetId,
		UserId: userId,
	}

	res, err := h.userClient.GetProfile(c, req)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "success",
		"data": gin.H{
			"id":             res.Id,
			"name":           res.Name,
			"username":       res.Username,
			"createdAt":      res.CreatedAt,
			"dob":            res.Dob,
			"followerCount":  res.FollowerCount,
			"followingCount": res.FollowingCount,
			"avatarUrl":      res.AvatarUrl,
			"bannerUrl":      res.BannerUrl,
			"bio":            res.Bio,
			"email": 	   	  res.Email,
			"isPrivate":      res.IsPrivate,
			"isVerified":     res.IsVerified,
			"isFollowing":    res.IsFollowing,
		},
	})
}

func (h UserHandler) UpdateUser(c *gin.Context) {
	id := c.GetString("sub")
	email := c.GetString("email")

	reqForm := UpdateUserRequest{}

	if err := c.ShouldBind(&reqForm); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	if reqForm.Username != nil ||  reqForm.Name != nil || reqForm.Gender != nil {
		if reqForm.Name != nil && (!isLetters(*reqForm.Name) || len(*reqForm.Name) < 4){
			c.JSON(400, gin.H{
				"error": "Name can only contain letters",
			})
			return
		}
		
		if (reqForm.Gender != nil || *reqForm.Gender == "") && *reqForm.Gender != "male" && *reqForm.Gender != "female" {
			c.JSON(400, gin.H{
				"error": "Gender must be either male or female",
			})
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

				
		req := &users.UpdateUserRequest{
			Id: id,
			Username: fallback(reqForm.Username, ""),
			Name: fallback(reqForm.Name, ""),
			Gender: fallback(reqForm.Gender, ""),
			Banner: bannerBytes,
			BannerContentType: bannerContentType,
			BannerExtension: bannerExt,
			Avatar: avatarBytes,
			AvatarContentType: avatarContentType,
			AvatarExtension: avatarExt,
		}

		_, err := h.userClient.UpdateUser(c, req)
		if err != nil {
			c.JSON(500, gin.H{
				"error": err.Error(),
			})
			return
		}

	}

	if reqForm.CurrentPassword != nil && reqForm.NewPassword != nil && reqForm.ConfirmPassword != nil {
		if *reqForm.NewPassword != *reqForm.ConfirmPassword {
			c.JSON(400, gin.H{
				"error": "New password and confirm password do not match",
			})
			return
		}

		req := &auth.UpdatePasswordRequest{
			Email: email,
			Password: *reqForm.CurrentPassword,
			NewPassword: *reqForm.NewPassword,
		}

		_, err := h.authClient.UpdatePassword(c, req)
		if err != nil {
			c.JSON(500, gin.H{
				"error": err.Error(),
			})
			return
		}
	}
}

func (h UserHandler) GetTopFollowedUser(c *gin.Context) {
	limit := c.Query("limit")
	if limit == "" {
		limit = "10"
	}

	quantity, err := strconv.Atoi(limit)

	if err != nil || quantity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "quantity must be a positive integer"})
		return
	}

	req := &users.GetTopFollowerAccountRequest{
		Limit: int32(quantity),
	}

	res, err := h.userClient.GetTopFollowerAccount(c, req)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	profiles := make([]struct {
		Id string `json:"id"`
		Name string `json:"name"`
		Username string `json:"username"`
		AvatarUrl string `json:"avatarUrl"`
		IsVerified bool `json:"isVerified"`
	}, len(res.Profiles))

	for i, profile := range res.Profiles {
		profiles[i] = struct {
			Id string `json:"id"`
			Name string `json:"name"`	
			Username string `json:"username"`
			AvatarUrl string `json:"avatarUrl"`
			IsVerified bool `json:"isVerified"`
		}{
			Id: profile.Id,
			Name: profile.Name,
			Username: profile.Username,
			AvatarUrl: profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	c.JSON(200, gin.H{
		"message": "success",
		"data": profiles,
	})
}

func (h UserHandler) SearchUserProfile(c *gin.Context) {
	var quantity int64
	query := c.Query("query")
	limit := c.DefaultQuery("limit", "4")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter is required"})
		return
	}
	limitInt, err := strconv.Atoi(limit); 
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
		return
	}

	quantity = int64(limitInt)

	req := &users.SearchUserProfileRequest{
		Query: query,
		Limit: quantity,
	}

	res, err := h.userClient.SearchUserProfile(c, req)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	profiles := make([]struct {
		Id string `json:"id"`
		Name string `json:"name"`
		Username string `json:"username"`
		IsVerified bool `json:"isVerified"`
		AvatarUrl string `json:"avatarUrl"`
		Bio string `json:"bio"`
	}, len(res.Profiles))

	for i, profile := range res.Profiles {
		profiles[i] = struct {
			Id string `json:"id"`
			Name string `json:"name"`	
			Username string `json:"username"`
			IsVerified bool `json:"isVerified"`
			AvatarUrl string `json:"avatarUrl"`
			Bio string `json:"bio"`
		}{
			Id: profile.Id,
			Name: profile.Name,
			Username: profile.Username,
			IsVerified: profile.IsVerified,
			AvatarUrl: profile.AvatarUrl,
			Bio: profile.Bio,
		}
	}

	c.JSON(200, gin.H{
		"message": "success",
		"data": profiles,
	})
}

func (h UserHandler) FollowUser(c *gin.Context) {
	followerID := c.GetString("sub")
	userID := c.Param("id")

	if followerID == userID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot follow yourself"})
		return
	}

	_, err := h.userClient.FollowUser(c, &users.FollowUserRequest{
		TargetId: followerID,
		UserId:     userID,
	})

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "success",
	})
}

func (h UserHandler) UnfollowUser(c *gin.Context) {
	followerID := c.GetString("sub")
	userID := c.Param("id")

	if followerID == userID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot unfollow yourself"})
		return
	}

	_, err := h.userClient.UnfollowUser(c, &users.UnfollowUserRequest{
		TargetId: followerID,
		UserId:     userID,
	})

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "success",
	})
}

func (h UserHandler) GetUserPrivate(c *gin.Context){
	userId := c.GetString("sub")

	req := &users.GetUserPrivateRequest{
		UserId: userId,
	}
	
	res, err := h.userClient.GetUserPrivate(c, req)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"data": res.IsPrivate,
	})
}

func (h UserHandler) UpdateUserPrivate(c *gin.Context){
	userId := c.GetString("sub")

	var req struct{
		IsPrivate bool `json:"isPrivate"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	updateReq := &users.UpdateUserPrivateRequest{
		UserId: userId,
		IsPrivate: req.IsPrivate,
	}
	_, err := h.userClient.UpdateUserPrivate(c, updateReq)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "success",
	})
}

func fallback(s *string, def string) string {
	if s != nil && *s != "" {
		return *s
	}
	return def
}