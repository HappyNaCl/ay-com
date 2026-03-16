package handler

import (
	"io"
	"mime/multipart"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/HappyNaCl/tpa-web/backend/gateway/sse"
	"github.com/HappyNaCl/tpa-web/backend/gateway/types"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/interaction"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/thread"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type ThreadHandler struct {
	threadClient thread.ThreadServiceClient
	userClient users.UserServiceClient
	interactionClient interaction.InteractionServiceClient
	redisClient *redis.Client
	timelineSSE *sse.TimelineSSE
	notifSSE *sse.NotificationSSE
}

type CreateThreadRequest struct {
	Audience   string                  `form:"audience" json:"audience"`
	Content    string                  `form:"content" json:"content"`
	Categories []string                `form:"categories" json:"categories"`
	Media      []*multipart.FileHeader `form:"media" json:"media" binding:"omitempty"`
	Community  *string                 `form:"community" json:"community"`
	ReplyingTo *string                 `form:"replyingTo" json:"replyingTo"`
}

type ThreadData struct {
	Id         				string 					`json:"id"`
	Author		 			*users.MiniProfile 		`json:"author"`
	CreatedAt   			int64 					`json:"createdAt"`
	Content     			string 					`json:"content"`
	Media           		[]*thread.ThreadMedia 	`json:"media"`
	Category 				[]string 				`json:"category"`
	CommunityName			*string 				`json:"communityName,omitempty"`
	RepostedBy 				*string 				`json:"repostedBy,omitempty"`
	ReplyingTo 				*string					`json:"replyingTo,omitempty"`
	IsPinned				bool   					`json:"isPinned"`
	RepostCount 	 		int64 					`json:"repostCount"`
	IsInitiallyReposted 	bool 					`json:"isInitiallyReposted"`
	LikeCount      	 		int64 					`json:"likeCount"`
	IsInitiallyLiked 		bool 					`json:"isInitiallyLiked"`
	BookmarkCount    		int64 					`json:"bookmarkCount"`
	IsInitiallyBookmarked	bool 					`json:"isInitiallyBookmarked"`
	Replies 				[]*ThreadData 			`json:"replies"`	
	Audience    			string 					`json:"audience"`
}

type GetThreadRequest struct {
	Limit int32 `json:"limit"`
	Page  int32 `json:"page"`
}

func NewThreadHandler(threadConn, userConn, interConn *grpc.ClientConn, redis *redis.Client, timelineSse *sse.TimelineSSE, notifSse *sse.NotificationSSE) *ThreadHandler {
	return &ThreadHandler{
		threadClient: thread.NewThreadServiceClient(threadConn),
		userClient: users.NewUserServiceClient(userConn),
		interactionClient: interaction.NewInteractionServiceClient(interConn),
		redisClient: redis,
		timelineSSE: timelineSse,
		notifSSE: notifSse,
	}
}

func (h *ThreadHandler) GetThreadCategories(c *gin.Context){
	req := &thread.GetThreadCategoriesRequest{}
	resp, err := h.threadClient.GetThreadCategories(c, req)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to get thread categories"})
		return
	}
	c.JSON(200, gin.H{"message": "success", "data": resp.Categories})
}	

func (h *ThreadHandler) CreateThread(c *gin.Context){
    var reqForm CreateThreadRequest
	userId := c.GetString("sub")
    if err := c.ShouldBind(&reqForm); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	threadMedia := make([]*thread.MediaInput, 0, len(reqForm.Media))
	for _, media := range reqForm.Media {
		mediaFile, err := media.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		mediaBytes, err := io.ReadAll(mediaFile)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read media file"})
			return
		}
		mediaFile.Close()

		mediaContentType := media.Header.Get("Content-Type")
		if !isValidFileType(mediaContentType) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid media file type"})
			return
		}

		threadMedia = append(threadMedia, &thread.MediaInput{
			Data:        mediaBytes,
			ContentType: mediaContentType,
			FileName:    media.Filename,
		})
	}

	req := &thread.CreateThreadRequest{
		UserId:   userId,
		Audience: reqForm.Audience,
		Content:  reqForm.Content,
		Categories: reqForm.Categories,
		CommunityId: reqForm.Community,
		Medias:  threadMedia,
		ReplyingTo: reqForm.ReplyingTo,
	}

	res, err := h.threadClient.CreateThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	miniProfile, err := h.userClient.GetMiniProfile(c, &users.GetMiniProfileRequest{
		Id: res.Thread.UserId,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
		return
	}
	if reqForm.ReplyingTo == nil {
		threadData := &ThreadData{
			Id:          	res.Thread.Id,
			CreatedAt:    	res.Thread.CreatedAt,
			Content:     	res.Thread.Content,	
			Author: 		miniProfile.Profile,
			Media:        	res.Thread.Media,
			Category:    	res.Thread.Categories,
			IsPinned:   	res.Thread.IsPinned,
		}
		zap.L().Sugar().Infof("%v", threadData)
		
		h.timelineSSE.UpdateGlobal(threadData)
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *ThreadHandler) GetFollowingThread(c *gin.Context) {
	limitStr := c.Query("limit")
	pageStr := c.Query("page")
	userId := c.GetString("sub")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
		return
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
		return
	}

	followingIds, err := h.userClient.GetFollowingId(c.Request.Context(), &users.GetFollowingIdRequest{
		UserId: userId,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	req := &thread.GetFollowingThreadRequest{
		Limit: int32(limit),
		Page:  int32(page),
		FollowerIds: followingIds.Ids,
	}

	res, err := h.threadClient.GetFollowingThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range res.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(res.Threads))
	for _, thread := range res.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(res.Threads))
	for _, thread := range res.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		threads = append(threads, threadData)
	}

	// Respond
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"limit":      limit,
			"page":       page,
			"totalRows":  res.TotalRows,
			"totalPages": res.TotalPages,
			"rows":       threads,
		},
	})
}

func (h *ThreadHandler) GetGlobalThreads(c *gin.Context) {
	// Parse and validate limit & page
	limitStr := c.Query("limit")
	pageStr := c.Query("page")
	userId := c.GetString("sub")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
		return
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
		return
	}

	req := &thread.GetGlobalThreadRequest{
		Limit: int32(limit),
		Page:  int32(page),
	}

	res, err := h.threadClient.GetGlobalThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range res.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(res.Threads))
	for _, thread := range res.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(res.Threads))
	for _, thread := range res.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		threads = append(threads, threadData)
	}

	// Respond
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"limit":      limit,
			"page":       page,
			"totalRows":  res.TotalRows,
			"totalPages": res.TotalPages,
			"rows":       threads,
		},
	})
}

func (h *ThreadHandler) GetThreadDetails(c *gin.Context){
	threadId := c.Param("threadId")
	userId := c.GetString("sub")

	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "threadId is required"})
		return
	}

	req := &thread.GetThreadDetailsRequest{
		ThreadId: threadId,
	}

	res, err := h.threadClient.GetThreadDetails(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	authorProfile, err := h.userClient.GetMiniProfile(c, &users.GetMiniProfileRequest{
		Id: res.Thread.UserId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	mainThreadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: []string{res.Thread.Id},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	mainThread := &ThreadData{
		Id:           res.Thread.Id,
		CreatedAt:    res.Thread.CreatedAt,
		Content:      res.Thread.Content,
		Media:        res.Thread.Media,
		Category:     res.Thread.Categories,
		IsPinned:     res.Thread.IsPinned,
		IsInitiallyLiked: 		mainThreadStats.Stats[res.Thread.Id].IsLiked,
		IsInitiallyBookmarked: 	mainThreadStats.Stats[res.Thread.Id].IsBookmarked,
		RepostCount:  		 	mainThreadStats.Stats[res.Thread.Id].RepostCount,
		IsInitiallyReposted:	mainThreadStats.Stats[res.Thread.Id].IsReposted,
		LikeCount:  		 	mainThreadStats.Stats[res.Thread.Id].LikeCount,
		Author: 	  		 	authorProfile.Profile,
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range res.Replies {
		userIDSet[thread.UserId] = struct{}{}
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}
	threadIds := make([]string, 0, len(res.Replies))
	for _, thread := range res.Replies {
		threadIds = append(threadIds, thread.Id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	replies := make([]*ThreadData, 0, len(res.Replies))
	for _, thread := range res.Replies {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		replies = append(replies, threadData)
	}

 	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"thread": mainThread,
			"replies": replies,
		},
	})
}

func (h *ThreadHandler) LikeThread(c *gin.Context) {
	userId := c.GetString("sub")
	threadId := c.Param("threadId")

	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "threadId is required"})
		return
	}

	req := &interaction.LikeThreadRequest{
		UserId:   userId,
		ThreadId: threadId,
	}

	res, err := h.interactionClient.LikeThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadInfo, err := h.threadClient.GetThreadInfoById(c, &thread.GetThreadInfoByIdRequest{
		ThreadId: threadId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	userInfo, err := h.userClient.GetMiniProfile(c, &users.GetMiniProfileRequest{
		Id: userId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	zap.L().Sugar().Info(userInfo.Profile.Username)
	h.notifSSE.SendNotification(threadInfo.UserId, types.ThreadEvent{
		Username: userInfo.Profile.Username,
		Type: "like",
	})

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.LikeCount})
}

func (h *ThreadHandler) UnlikeThread(c *gin.Context) {
	userId := c.GetString("sub")
	threadId := c.Param("threadId")

	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "threadId is required"})
		return
	}

	req := &interaction.UnlikeThreadRequest{
		UserId:   userId,
		ThreadId: threadId,
	}

	res, err := h.interactionClient.UnlikeThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.LikeCount})
}

func (h *ThreadHandler) BookmarkThread(c *gin.Context) {
	userId := c.GetString("sub")
	threadId := c.Param("threadId")

	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "threadId is required"})
		return
	}

	req := &interaction.BookmarkThreadRequest{
		UserId:   userId,
		ThreadId: threadId,
	}

	res, err := h.interactionClient.BookmarkThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.BookmarkCount})
}

func (h *ThreadHandler) UnbookmarkThread(c *gin.Context) {
	userId := c.GetString("sub")
	threadId := c.Param("threadId")

	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "threadId is required"})
		return
	}

	req := &interaction.UnbookmarkThreadRequest{
		UserId:   userId,
		ThreadId: threadId,
	}

	res, err := h.interactionClient.UnbookmarkThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.BookmarkCount})
}

func (h *ThreadHandler) RepostThread(c *gin.Context) {
	userId := c.GetString("sub")
	threadId := c.Param("threadId")

	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "threadId is required"})
		return
	}

	req := &interaction.RepostThreadRequest{
		UserId:   userId,
		ThreadId: threadId,
	}

	res, err := h.interactionClient.RepostThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadInfo, err := h.threadClient.GetThreadInfoById(c, &thread.GetThreadInfoByIdRequest{
		ThreadId: threadId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	userInfo, err := h.userClient.GetMiniProfile(c, &users.GetMiniProfileRequest{
		Id: threadInfo.UserId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.notifSSE.SendNotification(threadInfo.UserId, types.ThreadEvent{
		Username: userInfo.Profile.Username,
		Type: "repost",
	})

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.RepostCount})
}

func (h *ThreadHandler) UnrepostThread(c *gin.Context) {
	userId := c.GetString("sub")
	threadId := c.Param("threadId")

	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "threadId is required"})
		return
	}

	req := &interaction.UnrepostThreadRequest{
		UserId:   userId,
		ThreadId: threadId,
	}

	res, err := h.interactionClient.UnrepostThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.RepostCount})
}

func isValidFileType(fileType string) bool {
	allowedFileTypes := []string{"image/jpeg", "image/png", "image/gif", "video/mp4", "image/webp", "image/jpg"}
	return slices.Contains(allowedFileTypes, fileType)
}

func (h *ThreadHandler) GetUserThreads(c *gin.Context) {
	userId := c.Param("userId")

	if userId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	req := &thread.GetUserThreadsRequest{
		UserId: userId,
	}

	res, err := h.threadClient.GetUserThreads(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range res.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(res.Threads))
	for _, thread := range res.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(res.Threads))
	for _, thread := range res.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		threads = append(threads, threadData)
	}

	// Respond

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": threads})
}

func (h *ThreadHandler) GetUserLikedThreads(c *gin.Context) {
	userId := c.Param("userId")

	if userId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	req := &interaction.GetUserLikesRequest{
		UserId: userId,
	}

	userLikesRes, err := h.interactionClient.GetUserLikes(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadRes, err := h.threadClient.GetThreadByIds(c, &thread.GetThreadByIdsRequest{
		ThreadIds: userLikesRes.ThreadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range threadRes.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		threads = append(threads, threadData)
	}

	// Respond

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": threads})
}

func (h *ThreadHandler) GetUserReplies(c *gin.Context) {
	userId := c.Param("userId")

	if userId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	req := &thread.GetUserThreadsRequest{
		UserId: userId,
	}

	res, err := h.threadClient.GetUserReplies(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range res.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(res.Threads))
	for _, thread := range res.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}

	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(res.Threads))
	for _, thread := range res.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		threads = append(threads, threadData)
	}

	// Respond

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": threads})
}

func (h *ThreadHandler) GetUserMedia(c *gin.Context) {
	userId := c.Param("userId")

	if userId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	req := &thread.GetUserMediaRequest{
		UserId: userId,
	}

	res, err := h.threadClient.GetUserMedia(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.Media})
}

func (h *ThreadHandler) GetUserBookmarks(c *gin.Context) {
	userId := c.GetString("sub")

	if userId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	req := &interaction.GetUserBookmarksRequest{
		UserId: userId,

	}

	userBookmarksRes, err := h.interactionClient.GetUserBookmarks(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadRes, err := h.threadClient.GetThreadByIds(c, &thread.GetThreadByIdsRequest{
		ThreadIds: userBookmarksRes.ThreadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range threadRes.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		threads = append(threads, threadData)
	}

	// Respond

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": threads})
}


func (h* ThreadHandler) GetTopTags(c *gin.Context){
	num := c.Query("limit")
	if num == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "quantity is required"})
		return
	}

	quantity, err := strconv.Atoi(num)

	if err != nil || quantity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "quantity must be a positive integer"})
		return
	}

	req := &thread.GetTopTagsRequest{
		Num: int64(quantity),
	}
	res, err := h.threadClient.GetTopTags(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "success", "data": res.Tags})
}

func (h *ThreadHandler) GetTagRelatedThreads(c *gin.Context) {
	tag := c.Param("tag")
	userId := c.GetString("sub")

	if tag == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tag is required"})
		return
	}

	req := &thread.GetTagRelatedThreadRequest{
		Tag: tag,
	}
	zap.L().Sugar().Infof("%v", tag)
	relatedThreadIds, err := h.threadClient.GetTagRelatedThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	zap.L().Sugar().Infof("%v", relatedThreadIds)
	sortedThreadIds, err := h.interactionClient.GetSortedLikedThreads(c,
		 &interaction.GetSortedLikedThreadsRequest{
			ThreadIds: relatedThreadIds.ThreadIds,
		},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	zap.L().Sugar().Infof("%v", sortedThreadIds)
	threadRes, err := h.threadClient.GetThreadByIds(c, &thread.GetThreadByIdsRequest{
		ThreadIds: sortedThreadIds.ThreadIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range threadRes.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
		}
		threads = append(threads, threadData)
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": threads})
}

func (h *ThreadHandler) SearchRelatedThreads(c *gin.Context) {
	query := c.Query("query")
	userId := c.GetString("sub")
	categoriesParam := c.Query("categories")
	categories := strings.Split(categoriesParam, ",")
		sorted := c.DefaultQuery("sorted", "false")
	isSorted := sorted == "true"

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
		return
	}

	req := &thread.SearchRelatedThreadRequest{
		Query: query,
		Categories: categories,
		Sorted: isSorted,
	}

	threadRes, err := h.threadClient.SearchRelatedThread(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userIDSet := make(map[string]struct{})
	for _, thread := range threadRes.Threads {
		userIDSet[thread.UserId] = struct{}{}
	}
	threadIds := make([]string, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		threadIds = append(threadIds, thread.Id)
	}
	authorIds := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		authorIds = append(authorIds, id)
	}


	miniProfiles, err := h.userClient.GetMiniProfiles(c, &users.GetMiniProfilesRequest{
		Ids: authorIds,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	threadStats, err := h.interactionClient.GetThreadStats(c, &interaction.GetThreadStatsRequest{
		UserId:   userId,
		ThreadIds: threadIds,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profileMap := make(map[string]*users.MiniProfile)
	for _, profile := range miniProfiles.Profiles {
		profileMap[profile.Id] = &users.MiniProfile{
			Id:         profile.Id,
			Username:   profile.Username,
			Name:       profile.Name,
			AvatarUrl:  profile.AvatarUrl,
			IsVerified: profile.IsVerified,
		}
	}

	// Construct response threads
	threads := make([]*ThreadData, 0, len(threadRes.Threads))
	for _, thread := range threadRes.Threads {
		author, ok := profileMap[thread.UserId]
		if !ok {
			author = &users.MiniProfile{}
		}
		
		threadStat, ok := threadStats.Stats[thread.Id]
		if !ok {
			threadStat = &interaction.ThreadStats{
				RepostCount: 0,
				IsReposted:  false,
				LikeCount:   0,
				IsLiked:     false,
				IsBookmarked: false,
			}
		}

		threadData := &ThreadData{
			Id:        thread.Id,
			CreatedAt: thread.CreatedAt,
			Content:   thread.Content,
			Media:     thread.Media,
			Category:  thread.Categories,
			Author:    author,
			IsPinned:  thread.IsPinned,
			LikeCount: threadStat.LikeCount,
			IsInitiallyLiked: threadStat.IsLiked,
			IsInitiallyBookmarked: threadStat.IsBookmarked,
			RepostCount: threadStat.RepostCount,
			IsInitiallyReposted: threadStat.IsReposted,
			Audience: thread.Audience,
		}
		threads = append(threads, threadData)
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": threads})
}

func (h *ThreadHandler) SearchRelatedMedia(c *gin.Context){
	limitStr := c.Query("limit")
	pageStr := c.Query("page")
	query := c.Query("query")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
		return
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
		return
	}

	req := &thread.SearchRelatedMediaRequest{
		Limit: int32(limit),
		Page:  int32(page),
		Query: query,
	}

	res, err := h.threadClient.SearchRelatedMedia(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}


	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"limit":      limit,
			"page":       page,
			"totalRows":  res.TotalRows,
			"totalPages": res.TotalPages,
			"rows":       res.Media,
		},
	})
}

func (h *ThreadHandler) PinThread(c *gin.Context){
	threadId := c.Param("threadId")
	if threadId == ""{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "thread id is missing",
		})
		return
	}

	userId := c.GetString("sub")

	_, err := h.threadClient.PinThread(c.Request.Context(), &thread.PinThreadRequest{
		UserId: userId,
		ThreadId: threadId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return 
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
	})
}

func (h *ThreadHandler) UnpinThread(c *gin.Context){
	threadId := c.Param("threadId")
	if threadId == ""{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "thread id is missing",
		})
		return
	}

	userId := c.GetString("sub")

	_, err := h.threadClient.UnpinThread(c.Request.Context(), &thread.UnpinThreadRequest{
		UserId: userId,
		ThreadId: threadId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return 
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
	})
}

func (h *ThreadHandler) DeleteThread(c *gin.Context) {
	threadId := c.Param("threadId")
	if threadId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "thread id is required"})
		return
	}

	userId := c.GetString("sub")

	_, err := h.threadClient.DeleteThread(c.Request.Context(), &thread.DeleteThreadRequest{
		UserId:   userId,
		ThreadId: threadId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success"})
}

// CreateThreadCategory godoc
// @Summary Create a new thread category
// @Description Create a new thread category
// @Tags Thread		
// @Accept json
// @Produce json
// @Param category body string true "Category name"
// @Success 200 {object} types.SuccessResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /thread/categories [post]
func (h *ThreadHandler) CreateThreadCategory(c *gin.Context) {
	category := c.PostForm("category")

	if category == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category is required"})
		return
	}

	req := &thread.CreateThreadCategoryRequest{
		Category: category,
	}

	res, err := h.threadClient.CreateThreadCategory(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": res.Category,
	})
}

type UpdateThreadCategoryRequest struct {
	Category string `json:"category" form:"category" binding:"required"`
}

// UpdateThreadCategory godoc
// @Summary Update a thread category
// @Description Update a thread category
// @Tags Thread
// @Accept json
// @Produce json
// @Param categoryId path string true "Category ID"
// @Param category body UpdateThreadCategoryRequest true "Category name"
// @Success 200 {object} types.SuccessResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /thread/categories/{categoryId} [put]
func (h *ThreadHandler) UpdateThreadCategory(c *gin.Context) {
	categoryId := c.Param("categoryId")
	if categoryId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category id is required"})
		return
	}

	var updateReq UpdateThreadCategoryRequest
	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	req := &thread.UpdateThreadCategoryRequest{
		Id: categoryId,
		Category: updateReq.Category,
	}

	res, err := h.threadClient.UpdateThreadCategory(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": res.Category,
	})
}

// DeleteThreadCategory godoc
// @Summary Delete a thread category
// @Description Delete a thread category
// @Tags Thread
// @Accept json
// @Produce json
// @Param categoryId path string true "Category ID"
// @Success 200 {object} types.SuccessResponse	
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /thread/categories/{categoryId} [delete]
func (h *ThreadHandler) DeleteThreadCategory(c *gin.Context) {
	categoryId := c.Param("categoryId")
	if categoryId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category id is required"})
		return
	}

	req := &thread.DeleteThreadCategoryRequest{
		Id: categoryId,
	}

	_, err := h.threadClient.DeleteThreadCategory(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success"})
}