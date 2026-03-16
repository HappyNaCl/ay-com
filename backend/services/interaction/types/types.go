package types

import (
	"context"
)

type LikeService interface {
	GetLikeCounts(ctx context.Context, threadIds []string) (map[string]int64, error)
	GetUserLikes(ctx context.Context, userId string) ([]string, error)
	LikeCheck(ctx context.Context, userId string, threadIds []string) (map[string]bool, error)
	LikeThread(ctx context.Context, userId string, threadId string) (int64, error)
	UnlikeThread(ctx context.Context, userId string, threadId string) (int64, error)

	GetSortedLike(ctx context.Context, threadIds []string) ([]string, error)
}

type BookmarkService interface {
	GetBookmarkCounts(ctx context.Context, threadIds []string) (map[string]int64, error)
	GetUserBookmarks(ctx context.Context, userId string) ([]string, error)
	BookmarkCheck(ctx context.Context, userId string, threadIds []string) (map[string]bool, error)
	BookmarkThread(ctx context.Context, userId string, threadId string) (int64, error)
	UnbookmarkThread(ctx context.Context, userId string, threadId string) (int64, error)
}

type RepostService interface {
	GetRepostCounts(ctx context.Context, threadIds []string) (map[string]int64, error)
	GetUserReposts(ctx context.Context, userId string) ([]string, error)
	RepostCheck(ctx context.Context, userId string, threadIds []string) (map[string]bool, error)
	RepostThread(ctx context.Context, userId string, threadId string) (int64, error)
	UnrepostThread(ctx context.Context, userId string, threadId string) (int64, error)
}

type NotificationType string

const (
	LikeNotification       NotificationType = "Like"
	FollowNotification     NotificationType = "Follow"
	RepostNotification     NotificationType = "Repost"
	MentionNotification    NotificationType = "Mention"
)

type ThreadNotification struct {
	ThreadId string 				`json:"threadId"`
	ActorId  string 				`json:"actorId"`
	Type     NotificationType 		`json:"type"`
}
