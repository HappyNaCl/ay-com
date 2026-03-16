package service

import (
	"context"
	"fmt"
	"mime"
	"strings"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/common/config/page"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/thread"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"github.com/HappyNaCl/tpa-web/backend/services/thread/types"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ThreadMediaService struct {
	SupabaseConn *grpc.ClientConn
	db 	   *gorm.DB
}

func NewThreadMediaService(supabaseConn *grpc.ClientConn, db *gorm.DB) types.ThreadMediaService {
	return &ThreadMediaService{
		SupabaseConn: supabaseConn,
		db: db,
	}
}

func (s ThreadMediaService) UploadThreadMedia(ctx context.Context, threadId uuid.UUID, medias []*thread.MediaInput) ([]*model.ThreadMedia, error) {
	supabaseClient := supabase.NewSupabaseServiceClient(s.SupabaseConn)
	threadMedias := make([]*model.ThreadMedia, 0, len(medias))
	
	for i, m := range medias {
		ext, err := mime.ExtensionsByType(m.ContentType)
		if err != nil {
			return nil, err
		}

		req := &supabase.UploadImageRequest{
			FileData:    m.Data,
			ContentType: m.ContentType,
			FileName:    fmt.Sprintf("%d%s", i, ext[0]),
			FolderPath:  fmt.Sprintf("thread/%s", threadId),
		}

		sctx, scancel := context.WithTimeout(ctx, 10*time.Second)
		defer scancel()

		res, err := supabaseClient.UploadImage(sctx, req)
		if err != nil {
			return nil, err
		}

		media := &model.ThreadMedia{
			MediaUrl:  res.PublicUrl,
			ThreadId:  threadId,
			MediaType: model.MediaType(getMediaType(m.ContentType)),
		}

		threadMedias = append(threadMedias, media)
	}
	return threadMedias, nil
}

func (s ThreadMediaService) GetThreadMedia(ctx context.Context, userId string) ([]*model.ThreadMedia, error) {
	var threadMedias []*model.ThreadMedia

	err := s.db.WithContext(ctx).
    Table("thread_media").
    Joins("JOIN threads ON threads.id = thread_media.thread_id").
    Where("threads.user_id = ?", userId).
    Find(&threadMedias).Error
	
	if err != nil {
		return nil, err
	}

	return threadMedias, nil
}

func (s ThreadMediaService) GetRelatedMedia(ctx context.Context, p page.Pagination,  query string) (*page.Pagination, error) {
	var threadMedias []*model.ThreadMedia

	q := s.db.WithContext(ctx).
	Table("thread_media AS tm").
	Select("tm.*").
	Joins("JOIN threads t ON tm.thread_id = t.id").
	Order(clause.Expr{
		SQL:  "damerau_levenshtein(t.content, ?)",
		Vars: []interface{}{query},
	})

	q.Scopes(page.Paginate(&threadMedias, &p, s.db)).Find(&threadMedias)
	p.Rows = threadMedias
	// zap.L().Sugar().Infof("%v", threadMedias)
	return &p, nil
}

func getMediaType(contentType string) string {
	if strings.Contains(contentType, "image"){
		return "image"
	} else {
		return "video"
	}
}