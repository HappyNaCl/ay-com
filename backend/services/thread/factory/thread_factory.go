package factory

import (
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/google/uuid"
)

type ThreadFactory struct {}

func NewThreadFactory() *ThreadFactory {
	return &ThreadFactory{}
}

type ThreadOptions struct {
	ReplyingTo *uuid.UUID
	CommunityId *uuid.UUID
	Media []*model.ThreadMedia
	ScheduledAt *time.Time
}

type ThreadOption func(*ThreadOptions)

func (f ThreadFactory) WithReplyingTo(replyingTo *uuid.UUID) ThreadOption {
	return func(options *ThreadOptions) {
		options.ReplyingTo = replyingTo
	}
}

func (f ThreadFactory) WithCommunity(communityId *uuid.UUID) ThreadOption {
	return func(options *ThreadOptions) {
		options.CommunityId = communityId
	}
}

func (f ThreadFactory) WithMedia(media []*model.ThreadMedia) ThreadOption {
	return func(options *ThreadOptions) {
		options.Media = media
	}
}

func (f ThreadFactory) WithScheduledAt(scheduledAt *time.Time) ThreadOption {
	return func(options *ThreadOptions) {
		options.ScheduledAt = scheduledAt
	}
}

func (f ThreadFactory) CreateThread(id, userId uuid.UUID, content, audience string, categories []model.ThreadCategory, opts ...ThreadOption) model.Thread {
	options := &ThreadOptions{
		ReplyingTo: nil,
		CommunityId: nil,
		Media: nil,
		ScheduledAt: nil,
	}

	for _, o := range opts {
		o(options)
	}
	
	return model.Thread{
		Id: id,
		UserId: userId,
		ReplyingTo: options.ReplyingTo,
		CommunityId: options.CommunityId,
		Medias: options.Media,
		ScheduledAt: options.ScheduledAt,
		Content: content,
		Audience: model.Audience(audience),
		Categories: categories,
	}
}