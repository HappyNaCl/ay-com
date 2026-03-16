package handler

import (
	"context"
	"errors"
	"fmt"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/HappyNaCl/tpa-web/backend/services/supabase/types"
	"google.golang.org/grpc"
)

type SupabaseGrpcHandler struct {
	service types.SupabaseService

	supabase.UnimplementedSupabaseServiceServer
}

func NewSupabaseGrpcHandler(grpc *grpc.Server, service types.SupabaseService) {
	grpcHandler := &SupabaseGrpcHandler{
		service: service,
	}

	supabase.RegisterSupabaseServiceServer(grpc, grpcHandler)
}

var (
	ErrInvalidContentType = errors.New("invalid content type")
	ErrInvalidFileSize    = errors.New("invalid file size")
	ErrEmptyFolderPath   = errors.New("folder path is required")	
)

var allowedTypes = map[string]bool{
    "image/jpeg": true,
    "image/png": true,
    "image/webp": true,
    "image/svg+xml": true,
    "image/gif": true,
    "video/mp4": true,
    "video/webm": true,
    "video/ogg": true,
    "audio/mpeg": true,
    "audio/ogg": true,
    "audio/wav": true,
    "audio/mp4": true,
}

func (h *SupabaseGrpcHandler) UploadImage(ctx context.Context, req *supabase.UploadImageRequest) (*supabase.UploadImageResponse, error) {
	if !allowedTypes[req.ContentType]{
		return nil, ErrInvalidContentType
	}

	if req.FolderPath == ""{
		return nil, ErrEmptyFolderPath
	}

	completeFileName := fmt.Sprintf("%s/%s", req.FolderPath, req.FileName)
	url, err := h.service.UploadImage(req.FileData, completeFileName, req.ContentType)
	if err != nil {
		return nil, err
	}

	return &supabase.UploadImageResponse{
		PublicUrl: url,
	}, nil
}

func (h* SupabaseGrpcHandler) DeleteImage(ctx context.Context, req *supabase.DeleteImageRequest) (*supabase.DeleteImageResponse, error) {
	if req.Url == ""{
		return nil, ErrEmptyFolderPath
	}

	err := h.service.DeleteImage(req.Url)
	if err != nil {
		return nil, err
	}

	return &supabase.DeleteImageResponse{
		Success: true,
	}, nil
}