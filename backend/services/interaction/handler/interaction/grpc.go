package handler

import (
	"context"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/interaction"
	"github.com/HappyNaCl/tpa-web/backend/services/interaction/types"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type InteractionGrpcHandler struct {
	likeService types.LikeService
	bookmarkService types.BookmarkService
	repostService types.RepostService


	interaction.UnimplementedInteractionServiceServer
}

func NewInteractionGrpcHandler(conn *grpc.Server, likeService types.LikeService,
	 			bookmarkService types.BookmarkService, repostService types.RepostService) {
	grpcHandler := &InteractionGrpcHandler{
		likeService: likeService,
		bookmarkService: bookmarkService,
		repostService: repostService,
	}

	interaction.RegisterInteractionServiceServer(conn, grpcHandler)
}

func (h *InteractionGrpcHandler) GetLikeCounts(ctx context.Context, req *interaction.GetLikeCountsRequest) (*interaction.GetLikeCountsResponse, error) {
	threadIds := req.GetThreadIds()
	counts, err := h.likeService.GetLikeCounts(ctx, threadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.GetLikeCountsResponse{
		LikeCounts: make(map[string]int64),
	}

	for id, count := range counts {
		response.LikeCounts[id] = count
	}

	return response, nil
}

func (h *InteractionGrpcHandler) LikeThread(ctx context.Context, req *interaction.LikeThreadRequest) (*interaction.LikeThreadResponse, error) {
	userId := req.GetUserId()
	threadId := req.GetThreadId()

	count, err := h.likeService.LikeThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &interaction.LikeThreadResponse{
		LikeCount: count,
	}, nil
}

func (h *InteractionGrpcHandler) UnlikeThread(ctx context.Context, req *interaction.UnlikeThreadRequest) (*interaction.UnlikeThreadResponse, error) {
	userId := req.GetUserId()
	threadId := req.GetThreadId()

	count, err := h.likeService.UnlikeThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &interaction.UnlikeThreadResponse{
		LikeCount: count,
	}, nil
}

func (h *InteractionGrpcHandler) LikeCheck(ctx context.Context, req *interaction.LikeCheckRequest) (*interaction.LikeCheckResponse, error) {
	userId := req.GetUserId()
	threadIds := req.GetThreadIds()

	likeCheck, err := h.likeService.LikeCheck(ctx, userId, threadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.LikeCheckResponse{
		IsLiked: make(map[string]bool),
	}

	for id, liked := range likeCheck {
		response.IsLiked[id] = liked
	}

	return response, nil
}

func (h *InteractionGrpcHandler) GetBookmarkCounts(ctx context.Context, req *interaction.GetBookmarkCountsRequest) (*interaction.GetBookmarkCountsResponse, error) {
	threadIds := req.GetThreadIds()
	counts, err := h.bookmarkService.GetBookmarkCounts(ctx, threadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.GetBookmarkCountsResponse{
		BookmarkCounts: make(map[string]int64),
	}

	for id, count := range counts {
		response.BookmarkCounts[id] = count
	}

	return response, nil
}

func (h *InteractionGrpcHandler) BookmarkThread(ctx context.Context, req *interaction.BookmarkThreadRequest) (*interaction.BookmarkThreadResponse, error) {
	userId := req.GetUserId()
	threadId := req.GetThreadId()

	count, err := h.bookmarkService.BookmarkThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &interaction.BookmarkThreadResponse{
		BookmarkCount: count,
	}, nil
}

func (h *InteractionGrpcHandler) UnbookmarkThread(ctx context.Context, req *interaction.UnbookmarkThreadRequest) (*interaction.UnbookmarkThreadResponse, error) {
	userId := req.GetUserId()
	threadId := req.GetThreadId()

	count, err := h.bookmarkService.UnbookmarkThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &interaction.UnbookmarkThreadResponse{
		BookmarkCount: count,
	}, nil
}

func (h *InteractionGrpcHandler) BookmarkCheck(ctx context.Context, req *interaction.BookmarkCheckRequest) (*interaction.BookmarkCheckResponse, error) {
	userId := req.GetUserId()
	threadIds := req.GetThreadIds()

	bookmarkCheck, err := h.bookmarkService.BookmarkCheck(ctx, userId, threadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.BookmarkCheckResponse{
		IsBookmarked: make(map[string]bool),
	}

	for id, bookmarked := range bookmarkCheck {
		response.IsBookmarked[id] = bookmarked
	}

	return response, nil
}

func (h *InteractionGrpcHandler) GetRepostCounts(ctx context.Context, req *interaction.GetRepostCountsRequest) (*interaction.GetRepostCountsResponse, error) {
	threadIds := req.GetThreadIds()
	counts, err := h.repostService.GetRepostCounts(ctx, threadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.GetRepostCountsResponse{
		RepostCounts: make(map[string]int64),
	}

	for id, count := range counts {
		response.RepostCounts[id] = count
	}

	return response, nil
}

func (h *InteractionGrpcHandler) RepostThread(ctx context.Context, req *interaction.RepostThreadRequest) (*interaction.RepostThreadResponse, error) {
	userId := req.GetUserId()
	threadId := req.GetThreadId()

	count, err := h.repostService.RepostThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &interaction.RepostThreadResponse{
		RepostCount: count,
	}, nil
}

func (h *InteractionGrpcHandler) UnrepostThread(ctx context.Context, req *interaction.UnrepostThreadRequest) (*interaction.UnrepostThreadResponse, error) {
	userId := req.GetUserId()
	threadId := req.GetThreadId()

	count, err := h.repostService.UnrepostThread(ctx, userId, threadId)
	if err != nil {
		return nil, err
	}

	return &interaction.UnrepostThreadResponse{
		RepostCount: count,
	}, nil
}

func (h *InteractionGrpcHandler) RepostCheck(ctx context.Context, req *interaction.RepostCheckRequest) (*interaction.RepostCheckResponse, error) {
	userId := req.GetUserId()
	threadIds := req.GetThreadIds()

	repostCheck, err := h.repostService.RepostCheck(ctx, userId, threadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.RepostCheckResponse{
		IsReposted: make(map[string]bool),
	}

	for id, reposted := range repostCheck {
		response.IsReposted[id] = reposted
	}

	return response, nil
}

func (h *InteractionGrpcHandler) GetThreadStats(ctx context.Context, req *interaction.GetThreadStatsRequest) (*interaction.GetThreadStatsResponse, error) {
	threadIds := req.GetThreadIds()
	likeCounts, err := h.likeService.GetLikeCounts(ctx, threadIds)
	if err != nil {
		return nil, err
	}

	repostCounts, err := h.repostService.GetRepostCounts(ctx, threadIds)
	if err != nil {
		return nil, err
	}

	likeCheck, err := h.likeService.LikeCheck(ctx, req.GetUserId(), threadIds)
	if err != nil {
		return nil, err
	}

	bookmarkCheck, err := h.bookmarkService.BookmarkCheck(ctx, req.GetUserId(), threadIds)
	if err != nil {
		return nil, err
	}

	repostCheck, err := h.repostService.RepostCheck(ctx, req.GetUserId(), threadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.GetThreadStatsResponse{
		Stats: make(map[string]*interaction.ThreadStats),
	}

	for _, id := range threadIds {
		response.Stats[id] = &interaction.ThreadStats{
			LikeCount:     likeCounts[id],
			RepostCount:   repostCounts[id],
			IsLiked:       likeCheck[id],
			IsBookmarked:  bookmarkCheck[id],
			IsReposted:    repostCheck[id],
		}
	}

	return response, nil
}

func (h *InteractionGrpcHandler) GetUserLikes(ctx context.Context, req *interaction.GetUserLikesRequest) (*interaction.GetUserLikesResponse, error) {
	userId := req.GetUserId()
	likes, err := h.likeService.GetUserLikes(ctx, userId)
	if err != nil {
		return nil, err
	}

	response := &interaction.GetUserLikesResponse{
		ThreadIds: likes,
	}

	return response, nil
}

func (h *InteractionGrpcHandler) GetUserBookmarks(ctx context.Context, req *interaction.GetUserBookmarksRequest) (*interaction.GetUserBookmarksResponse, error) {
	userId := req.GetUserId()
	bookmarks, err := h.bookmarkService.GetUserBookmarks(ctx, userId)
	if err != nil {
		return nil, err
	}

	response := &interaction.GetUserBookmarksResponse{
		ThreadIds: bookmarks,
	}

	return response, nil
}

func (h *InteractionGrpcHandler) GetSortedLikedThreads(ctx context.Context, req *interaction.GetSortedLikedThreadsRequest) (*interaction.GetSortedLikedThreadsResponse, error) {
	zap.L().Sugar().Infof("GetSortedLikedThreads: %v", req.ThreadIds)
	sortedThreads, err := h.likeService.GetSortedLike(ctx, req.ThreadIds)
	if err != nil {
		return nil, err
	}

	response := &interaction.GetSortedLikedThreadsResponse{
		ThreadIds: sortedThreads,
	}

	return response, nil
}