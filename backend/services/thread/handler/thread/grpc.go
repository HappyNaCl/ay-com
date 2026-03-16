package thread

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"

	"slices"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config/page"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/thread"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/factory"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/types"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ThreadGrpcHandler struct {
	threadService types.ThreadService
	threadMediaService types.ThreadMediaService
	threadCategoryService types.ThreadCategoryService
	tagService types.TagService

	thread.UnimplementedThreadServiceServer
}

type RequestPayload struct {
	Text string `json:"text,omitempty"`
}

type ResponsePayload struct {
	Prediction int `json:"prediction"`
}

func NewThreadGrpcHandler(grpc *grpc.Server, threadService types.ThreadService,
		 				  mediaService types.ThreadMediaService,
						  categoryService types.ThreadCategoryService,
						  tagService types.TagService) {
	grpcHandler := &ThreadGrpcHandler{
		threadService: threadService,
		threadMediaService: mediaService,
		threadCategoryService: categoryService,
		tagService: tagService,
	}

	thread.RegisterThreadServiceServer(grpc, grpcHandler)
}

func (h *ThreadGrpcHandler) CreateThread(ctx context.Context, req *thread.CreateThreadRequest) (*thread.CreateThreadResponse, error) {
	if strings.Trim(req.Content, " ") == "" {
		return nil, status.Errorf(codes.InvalidArgument, "content is required")
	}

	requestPayload := &RequestPayload{
		Text: req.Content,
	}

	jsonData, err := json.Marshal(requestPayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to marshal ai request payload: %v", err)
	}

	aiReq, err := http.NewRequest("POST", os.Getenv("AI_SERVICE_URL"), strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create ai request: %v", err)
	}

	aiReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(aiReq)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to send ai request: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to read ai response: %v", err)
	}

	var responsePayload ResponsePayload
	err = json.Unmarshal(body, &responsePayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmarshal ai response: %v", err)
	}

	if responsePayload.Prediction == 1 { 
		return nil, status.Errorf(codes.InvalidArgument, "content is not allowed")
	}
	
	resp.Body.Close()
	if req.UserId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "userId is required")
	}

	if req.Audience == "" {
		return nil, status.Errorf(codes.InvalidArgument, "audience is required")
	}

	if len(req.Categories) == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "categories is required")
	}

	if len(req.Medias) > 4 {
		return nil, status.Errorf(codes.InvalidArgument, "maximum media quantity is 4")
	}

	for _, media := range req.Medias{
		if !isValidFileType(media.ContentType) {
			return nil, status.Errorf(codes.InvalidArgument, "invalid file type: %s", media.ContentType)
		}

		if len(media.Data) > 10*1024*1024 {
			return nil, status.Errorf(codes.InvalidArgument, "file size exceeds 10MB: %d", len(media.Data))
		}
	}
	
	threadFactory := factory.NewThreadFactory()
	var communityId *uuid.UUID = nil
	var replyingTo *uuid.UUID = nil 

	categoryFactory := factory.NewThreadCategoryFactory()

	if req.CommunityId != nil {
		id, err := uuid.Parse(*req.CommunityId)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid communityId: %v", err)
		}
		communityId = &id
	}

	if req.ReplyingTo != nil {
		id, err := uuid.Parse(*req.ReplyingTo)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid replyingTo: %v", err)
		}
		replyingTo = &id
	}
	
	// var scheduledTime *time.Time = nil
	// if req.ScheduledAt != nil {
	// 	if *req.ScheduledAt < time.Now().Unix() {
	// 		return nil, status.Errorf(codes.InvalidArgument, "scheduledAt must be in the future")
	// 	}
	// 	t := time.Unix(int64(*req.ScheduledAt), 0)
	// 	scheduledTime = &t
	// }

	threadId := uuid.New()

	threadMedia, err := h.threadMediaService.UploadThreadMedia(ctx, threadId, req.Medias)
	if err != nil {
		zap.L().Sugar().Errorf("failed to upload thread media: %v", err)
		return nil, err
	}


	threadModel := threadFactory.CreateThread(
		threadId,
		uuid.MustParse(req.UserId),
		req.Content,
		req.Audience,
		categoryFactory.CreateThreadCategories(req.Categories),
		threadFactory.WithReplyingTo(replyingTo),
		threadFactory.WithCommunity(communityId),
		threadFactory.WithMedia(threadMedia),
		// threadFactory.WithScheduledAt(scheduledTime),
	)

	err = h.threadService.CreateThread(ctx, &threadModel)

	if err != nil {
		return nil, err
	}

	tMedia := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
	for _, media := range threadModel.Medias {
		tMedia = append(tMedia, &thread.ThreadMedia{
			Id: media.Id.String(),
			ThreadId: media.ThreadId.String(),
			Url: media.MediaUrl,
			MediaType: string(media.MediaType),
		})
	}

	return &thread.CreateThreadResponse{
		Status: true,
		Thread: &thread.Thread{
			Id: threadModel.Id.String(),
			UserId: threadModel.UserId.String(),
			Content: threadModel.Content,
			Audience: string(threadModel.Audience),
			CreatedAt: threadModel.CreatedAt.Unix(),
			Media: tMedia,
			Categories: req.Categories,
		},
	}, nil
}

func isValidFileType(fileType string) bool {
	allowedFileTypes := []string{"image/jpeg", "image/png", "image/gif", "video/mp4", "image/webp", "image/jpg"}
	return slices.Contains(allowedFileTypes, fileType)
}

func (h *ThreadGrpcHandler) GetThreadCategories(ctx context.Context, req *thread.GetThreadCategoriesRequest) (*thread.GetThreadCategoriesResponse, error){
	categories, err := h.threadCategoryService.GetThreadCategories(ctx)

	if err != nil {
		return nil, err
	}

	var categoryArr []*thread.ThreadCategories

	for _, category := range categories {
		cat := &thread.ThreadCategories{
			Id: category.Id.String(),
			Category: category.Name,
		}

		categoryArr = append(categoryArr, cat)
	}

	return &thread.GetThreadCategoriesResponse{
		Categories: categoryArr,
	} , nil
}

func (h* ThreadGrpcHandler) GetGlobalThread(ctx context.Context, req *thread.GetGlobalThreadRequest) (*thread.GetGlobalThreadResponse, error){
	pagination := page.Pagination{
		Limit: int(req.Limit),
		Page: int(req.Page),
		Sort: "created_at desc",
	}

	res, err := h.threadService.GetGlobalThread(ctx, pagination)

	if err != nil {
		return nil, err
	}

	var threads []*thread.Thread

	for _, threadModel := range res.Rows.([]*model.Thread) {
		medias := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
		for _, media := range threadModel.Medias {
			mediaModel := &thread.ThreadMedia{
				Id: media.Id.String(),
				ThreadId: media.ThreadId.String(),
				Url: media.MediaUrl,
				MediaType: string(media.MediaType),
			}

			medias = append(medias, mediaModel)
		}

		categories := make([]string, 0, len(threadModel.Categories))
		for _, category := range threadModel.Categories {
			categories = append(categories, category.Id.String())
		}

		threads = append(threads, &thread.Thread{
			Id: threadModel.Id.String(),
			UserId: threadModel.UserId.String(),
			Content: threadModel.Content,
			Audience: string(threadModel.Audience),
			CreatedAt: threadModel.CreatedAt.Unix(),
			Media: medias,
			Categories: categories,
		})
	}


	return &thread.GetGlobalThreadResponse{
		Limit: req.Limit,
		Page: req.Page,
		TotalRows: int32(res.TotalRows),
		TotalPages: int32(res.TotalPages),
		Threads: threads,
	}, nil
}

func (h* ThreadGrpcHandler) GetFollowingThread(ctx context.Context, req *thread.GetFollowingThreadRequest) (*thread.GetFollowingThreadResponse, error){
	pagination := page.Pagination{
		Limit: int(req.Limit),
		Page: int(req.Page),
		Sort: "created_at desc",
	}

	res, err := h.threadService.GetFollowerThreads(ctx, pagination, req.FollowerIds)

	if err != nil {
		return nil, err
	}

	var threads []*thread.Thread

	for _, threadModel := range res.Rows.([]*model.Thread) {
		medias := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
		for _, media := range threadModel.Medias {
			mediaModel := &thread.ThreadMedia{
				Id: media.Id.String(),
				ThreadId: media.ThreadId.String(),
				Url: media.MediaUrl,
				MediaType: string(media.MediaType),
			}

			medias = append(medias, mediaModel)
		}

		categories := make([]string, 0, len(threadModel.Categories))
		for _, category := range threadModel.Categories {
			categories = append(categories, category.Id.String())
		}

		threads = append(threads, &thread.Thread{
			Id: threadModel.Id.String(),
			UserId: threadModel.UserId.String(),
			Content: threadModel.Content,
			Audience: string(threadModel.Audience),
			CreatedAt: threadModel.CreatedAt.Unix(),
			Media: medias,
			Categories: categories,
		})
	}


	return &thread.GetFollowingThreadResponse{
		Limit: req.Limit,
		Page: req.Page,
		TotalRows: int32(res.TotalRows),
		TotalPages: int32(res.TotalPages),
		Threads: threads,
	}, nil
}

func (h* ThreadGrpcHandler) GetThreadInfoById(ctx context.Context, req *thread.GetThreadInfoByIdRequest) (*thread.GetThreadInfoByIdResponse, error){
	if req.ThreadId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "threadId is required")
	}

	id, err := uuid.Parse(req.ThreadId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid threadId: %v", err)
	}

	threadModel, err := h.threadService.GetThreadInfoByID(ctx, id.String())
	if err != nil {
		return nil, err
	}

	return &thread.GetThreadInfoByIdResponse{
		Id: threadModel.Id.String(),
		UserId: threadModel.UserId.String(),
		Content: threadModel.Content,
	}, nil
}

func (h *ThreadGrpcHandler) GetThreadDetails(ctx context.Context, req *thread.GetThreadDetailsRequest) (*thread.GetThreadDetailsResponse, error) {
	if req.ThreadId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "threadId is required")
	}

	id, err := uuid.Parse(req.ThreadId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid threadId: %v", err)
	}

	threadModel, err := h.threadService.GetThreadDetails(ctx, id.String())
	if err != nil {
		return nil, err
	}

	medias := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
	for _, media := range threadModel.Medias {
		mediaModel := &thread.ThreadMedia{
			Id: media.Id.String(),
			ThreadId: media.ThreadId.String(),
			Url: media.MediaUrl,
			MediaType: string(media.MediaType),
		}

		medias = append(medias, mediaModel)
	}

	categories := make([]string, 0, len(threadModel.Categories))
	for _, category := range threadModel.Categories {
		categories = append(categories, category.Id.String())
	}

	threadRes := &thread.Thread{
		Id: threadModel.Id.String(),
		UserId: threadModel.UserId.String(),
		Content: threadModel.Content,
		Audience: string(threadModel.Audience),
		CreatedAt: threadModel.CreatedAt.Unix(),
		Media: medias,
		Categories: categories,
	}

	var replies []*thread.Thread

	for _, reply := range threadModel.Replies {
		medias := make([]*thread.ThreadMedia, 0, len(reply.Medias))
		for _, media := range reply.Medias {
			mediaModel := &thread.ThreadMedia{
				Id: media.Id.String(),
				ThreadId: media.ThreadId.String(),
				Url: media.MediaUrl,
				MediaType: string(media.MediaType),
			}

			medias = append(medias, mediaModel)
		}

		categories := make([]string, 0, len(reply.Categories))
		for _, category := range reply.Categories {
			categories = append(categories, category.Id.String())
		}

		replies = append(replies, &thread.Thread{
			Id: reply.Id.String(),
			UserId: reply.UserId.String(),
			Content: reply.Content,
			Audience: string(reply.Audience),
			CreatedAt: reply.CreatedAt.Unix(),
			Media: medias,
			Categories: categories,
		})
	}
	

	return &thread.GetThreadDetailsResponse{
		Thread: threadRes,
		Replies: replies,
	}, nil
}

func (h *ThreadGrpcHandler) GetUserThreads(ctx context.Context, req *thread.GetUserThreadsRequest) (*thread.GetUserThreadsResponse, error) {
	if req.UserId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "userId is required")
	}
	
	res, err := h.threadService.GetUserThreads(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	var threads []*thread.Thread

	for _, threadModel := range res {
		medias := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
		for _, media := range threadModel.Medias {
			mediaModel := &thread.ThreadMedia{
				Id: media.Id.String(),
				ThreadId: media.ThreadId.String(),
				Url: media.MediaUrl,
				MediaType: string(media.MediaType),
			}

			medias = append(medias, mediaModel)
		}

		categories := make([]string, 0, len(threadModel.Categories))
		for _, category := range threadModel.Categories {
			categories = append(categories, category.Id.String())
		}

		threads = append(threads, &thread.Thread{
			Id: threadModel.Id.String(),
			UserId: threadModel.UserId.String(),
			Content: threadModel.Content,
			Audience: string(threadModel.Audience),
			CreatedAt: threadModel.CreatedAt.Unix(),
			Media: medias,
			Categories: categories,
			IsPinned: threadModel.IsPinned,
		})
	}

	return &thread.GetUserThreadsResponse{
		Threads: threads,
	}, nil
}

func (h *ThreadGrpcHandler) GetUserReplies(ctx context.Context, req *thread.GetUserThreadsRequest) (*thread.GetUserThreadsResponse, error) {
	if req.UserId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "userId is required")
	}
	
	res, err := h.threadService.GetUserReplies(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	var threads []*thread.Thread

	for _, threadModel := range res {
		medias := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
		for _, media := range threadModel.Medias {
			mediaModel := &thread.ThreadMedia{
				Id: media.Id.String(),
				ThreadId: media.ThreadId.String(),
				Url: media.MediaUrl,
				MediaType: string(media.MediaType),
			}

			medias = append(medias, mediaModel)
		}

		categories := make([]string, 0, len(threadModel.Categories))
		for _, category := range threadModel.Categories {
			categories = append(categories, category.Id.String())
		}

		threads = append(threads, &thread.Thread{
			Id: threadModel.Id.String(),
			UserId: threadModel.UserId.String(),
			Content: threadModel.Content,
			Audience: string(threadModel.Audience),
			CreatedAt: threadModel.CreatedAt.Unix(),
			Media: medias,
			Categories: categories,
			IsPinned: threadModel.IsPinned,
		})
	}

	return &thread.GetUserThreadsResponse{
		Threads: threads,
	}, nil
}

func (h *ThreadGrpcHandler) GetThreadByIds(ctx context.Context, req *thread.GetThreadByIdsRequest) (*thread.GetThreadByIdsResponse, error) {
	if len(req.ThreadIds) == 0  {
		return &thread.GetThreadByIdsResponse{
			Threads	: make([]*thread.Thread, 0),
		}, nil
	}


	res, err := h.threadService.GetThreadByIds(ctx, req.ThreadIds)
	if err != nil {
		return nil, err
	}

	var threads []*thread.Thread

	for _, threadModel := range res {
		medias := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
		for _, media := range threadModel.Medias {
			mediaModel := &thread.ThreadMedia{
				Id: media.Id.String(),
				ThreadId: media.ThreadId.String(),
				Url: media.MediaUrl,
				MediaType: string(media.MediaType),
			}

			medias = append(medias, mediaModel)
		}

		categories := make([]string, 0, len(threadModel.Categories))
		for _, category := range threadModel.Categories {
			categories = append(categories, category.Id.String())
		}

		threads = append(threads, &thread.Thread{
			Id: threadModel.Id.String(),
			UserId: threadModel.UserId.String(),
			Content: threadModel.Content,
			Audience: string(threadModel.Audience),
			CreatedAt: threadModel.CreatedAt.Unix(),
			Media: medias,
			Categories: categories,
		})
	}

	return &thread.GetThreadByIdsResponse{
		Threads	: threads,
	}, nil
}

func (h *ThreadGrpcHandler) GetUserMedia(ctx context.Context, req *thread.GetUserMediaRequest) (*thread.GetUserMediaResponse, error) {
	if req.UserId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "userId is required")
	}
	
	res, err := h.threadMediaService.GetThreadMedia(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	medias := make([]*thread.ThreadMedia, 0, len(res))
	for _, media := range res {
		medias = append(medias, &thread.ThreadMedia{
			Id: media.Id.String(),
			ThreadId: media.ThreadId.String(),
			Url: media.MediaUrl,
			MediaType: string(media.MediaType),
		})
	}

	return &thread.GetUserMediaResponse{
		Media: medias,
	}, nil
}

func (h *ThreadGrpcHandler) GetTopTags(ctx context.Context, req *thread.GetTopTagsRequest) (*thread.GetTopTagsResponse, error) {
	if req.Num == 0 {
		req.Num = 5
	}

	res, err := h.tagService.GetTopTags(ctx, int(req.Num))
	if err != nil {
		return nil, err
	}

	tags := make([]*thread.Tag, 0, len(res))
	for _, tag := range res {
		tags = append(tags, &thread.Tag{
			Name: tag.Tag,
			Count: int64(tag.Count),
		})
	}

	return &thread.GetTopTagsResponse{
		Tags: tags,
	}, nil
}

func (h *ThreadGrpcHandler) GetTagRelatedThread(ctx context.Context, req *thread.GetTagRelatedThreadRequest) (*thread.GetTagRelatedThreadResponse, error) {
	if req.Tag == "" {
		return nil, status.Errorf(codes.InvalidArgument, "tag is required")
	}
	res, err := h.threadService.GetThreadsByTag(ctx, req.Tag)
	if err != nil {
		return nil, err
	}
	
	return &thread.GetTagRelatedThreadResponse{
		ThreadIds: res,
	}, nil
}

func (h *ThreadGrpcHandler) SearchRelatedThread(ctx context.Context, req *thread.SearchRelatedThreadRequest) (*thread.SearchRelatedThreadResponse, error) {
	if req.Query == "" {
		return nil, status.Errorf(codes.InvalidArgument, "query is required")
	}
	zap.L().Sugar().Infof("searching related thread with query: %s", req.Query)
	res, err := h.threadService.SearchRelatedThread(ctx, req.Query, req.Sorted, req.Categories)
	if err != nil {
		return nil, err
	}

	var threads []*thread.Thread

	for _, threadModel := range res {
		medias := make([]*thread.ThreadMedia, 0, len(threadModel.Medias))
		for _, media := range threadModel.Medias {
			mediaModel := &thread.ThreadMedia{
				Id: media.Id.String(),
				ThreadId: media.ThreadId.String(),
				Url: media.MediaUrl,
				MediaType: string(media.MediaType),
			}

			medias = append(medias, mediaModel)
		}

		categories := make([]string, 0, len(threadModel.Categories))
		for _, category := range threadModel.Categories {
			categories = append(categories, category.Id.String())
		}

		threads = append(threads, &thread.Thread{
			Id: threadModel.Id.String(),
			UserId: threadModel.UserId.String(),
			Content: threadModel.Content,
			Audience: string(threadModel.Audience),
			CreatedAt: threadModel.CreatedAt.Unix(),
			Media: medias,
			Categories: categories,
		})
	}

	return &thread.SearchRelatedThreadResponse{
		Threads: threads,
	}, nil
}

func (h *ThreadGrpcHandler) SearchRelatedMedia(ctx context.Context, req *thread.SearchRelatedMediaRequest) (*thread.SearchRelatedMediaResponse, error) {
	if req.Query == "" {
		return nil, status.Errorf(codes.InvalidArgument, "query is required")
	}

	pagination := page.Pagination{
		Limit: int(req.Limit),
		Page: int(req.Page),
		Sort: "created_at desc",
	}

	zap.L().Sugar().Infof("%v", pagination)

	res, err := h.threadMediaService.GetRelatedMedia(ctx, pagination, req.Query)
	if err != nil {
		return nil, err
	}

	var medias []*thread.ThreadMedia

	for _, mediaModel := range res.Rows.([]*model.ThreadMedia) {
		media := &thread.ThreadMedia{
			Id: mediaModel.Id.String(),
			ThreadId: mediaModel.ThreadId.String(),
			Url: mediaModel.MediaUrl,
			MediaType: string(mediaModel.MediaType),
		}

		medias = append(medias, media)
	}

	zap.L().Sugar().Infof("%d", len(medias))

	return &thread.SearchRelatedMediaResponse{
		Limit: req.Limit,
		Page: req.Page,
		TotalRows: int32(res.TotalRows),
		TotalPages: int32(res.TotalPages),
		Media: medias,
	}, nil
}

func (h *ThreadGrpcHandler) PinThread(ctx context.Context, req *thread.PinThreadRequest) (*thread.PinThreadResponse, error){
	var threadId, userId uuid.UUID
	if id, err := uuid.Parse(req.ThreadId); err != nil{
		return nil, err
	}else {
		threadId = id
	}

	if id, err := uuid.Parse(req.UserId); err != nil {
		return nil, err
	}else{
		userId = id
	}

	err := h.threadService.PinThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &thread.PinThreadResponse{}, nil
}

func (h *ThreadGrpcHandler) UnpinThread(ctx context.Context, req *thread.UnpinThreadRequest) (*thread.UnpinThreadResponse, error){
	var threadId, userId uuid.UUID
	if id, err := uuid.Parse(req.ThreadId); err != nil{
		return nil, err
	}else {
		threadId = id
	}

	if id, err := uuid.Parse(req.UserId); err != nil {
		return nil, err
	}else{
		userId = id
	}

	err := h.threadService.UnpinThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &thread.UnpinThreadResponse{}, nil
}

func (h *ThreadGrpcHandler) DeleteThread(ctx context.Context, req *thread.DeleteThreadRequest) (*thread.DeleteThreadResponse, error){
		var threadId, userId uuid.UUID
	if id, err := uuid.Parse(req.ThreadId); err != nil{
		return nil, err
	}else {
		threadId = id
	}

	if id, err := uuid.Parse(req.UserId); err != nil {
		return nil, err
	}else{
		userId = id
	}

	err := h.threadService.DeleteThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &thread.DeleteThreadResponse{}, nil
}

func (h *ThreadGrpcHandler) UpdateThreadCategory(ctx context.Context, req *thread.UpdateThreadCategoryRequest) (*thread.UpdateThreadCategoryResponse, error) {
	if req.Category == "" {
		return nil, status.Errorf(codes.InvalidArgument, "category is required")
	}

	threadUuid, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid thread id: %v", err)
	}

	newCategory, err := h.threadCategoryService.UpdateThreadCategory(ctx, threadUuid, req.Category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update thread category: %v", err)
	}

	return &thread.UpdateThreadCategoryResponse{
		Id: newCategory.Id.String(),
		Category: newCategory.Name,
	}, nil
}

func (h *ThreadGrpcHandler) CreateThreadCategory(ctx context.Context, req *thread.CreateThreadCategoryRequest) (*thread.CreateThreadCategoryResponse, error) {
	if req.Category == "" {
		return nil, status.Errorf(codes.InvalidArgument, "category is required")
	}

	newCategory, err := h.threadCategoryService.CreateThreadCategory(ctx, req.Category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create thread category: %v", err)
	}

	return &thread.CreateThreadCategoryResponse{
		Id: newCategory.Id.String(),
		Category: newCategory.Name,
	}, nil
}

func (h *ThreadGrpcHandler) DeleteThreadCategory(ctx context.Context, req *thread.DeleteThreadCategoryRequest) (*thread.DeleteThreadCategoryResponse, error) {
	if req.Id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "id is required")
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid id: %v", err)
	}

	err = h.threadCategoryService.DeleteThreadCategory(ctx, id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete thread category: %v", err)
	}

	return &thread.DeleteThreadCategoryResponse{}, nil
}