package service

import (
	"context"
	"fmt"
	"mime"
	"strings"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/message"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/HappyNaCl/tpa-web/backend/services/message/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChatMediaService struct {
	supabase supabase.SupabaseServiceClient
	db	   *gorm.DB
}

func NewChatMediaService(supabase supabase.SupabaseServiceClient, db *gorm.DB) *ChatMediaService {
	return &ChatMediaService{
		supabase: supabase,
		db: db,
	}
}

func (s *ChatMediaService) UploadChatMedia(ctx context.Context, chatId string, medias []*message.ChatMedia) ([]*model.ChatMedia, error) {
	chatMedias := make([]*model.ChatMedia, 0, len(medias))
	for _, m := range medias {
		ext, err := mime.ExtensionsByType(m.MediaContentType)
		if err != nil {
			return nil, err
		}

		req := &supabase.UploadImageRequest{
			FileData:    m.Media,
			ContentType: m.MediaContentType,
			FileName:    fmt.Sprintf("%s%s", uuid.NewString(), ext[0]),
			FolderPath:  fmt.Sprintf("chat/%s", chatId),
		}
		sctx, scancel := context.WithTimeout(ctx, 10*time.Second)
		defer scancel()
		res, err := s.supabase.UploadImage(sctx, req)
		if err != nil {
			return nil, err	
		}

		media := &model.ChatMedia{
			ChatMediaUrl:  res.PublicUrl,
			ChatId:    uuid.MustParse(chatId),
			ChatMediaType: getMediaType(m.MediaContentType),
		}
		chatMedias = append(chatMedias, media)
	}

	return chatMedias, nil
}

func getMediaType(contentType string) string {
	if strings.Contains(contentType, "image"){
		return "image"
	} else {
		return "video"
	}
}