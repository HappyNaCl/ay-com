package handler

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type TestHandler struct {
	supabaseClient supabase.SupabaseServiceClient
}

func NewTestHandler(conn *grpc.ClientConn) *TestHandler {
	return &TestHandler{
		supabaseClient: supabase.NewSupabaseServiceClient(conn),
	}
}

func (h* TestHandler) UploadImage(c *gin.Context){
	img, err := c.FormFile("image")
	if err != nil {
		c.JSON(400, gin.H{"error": "failed to get image"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	ext := filepath.Ext(img.Filename)
	fileName := fmt.Sprintf("%s%s", "hello", ext)

	file, err := img.Open()
    if err != nil {
        c.JSON(400, gin.H{"error": "failed to open image file"})
        return
    }
    defer file.Close()

	fileData, err := io.ReadAll(file)
    if err != nil {
        c.JSON(400, gin.H{"error": "failed to read file data"})
        return
    }

	req := &supabase.UploadImageRequest{
		FileData: fileData,
		FileName: fileName,
		FolderPath: "test",
		ContentType: img.Header.Get("Content-Type"),
	}

	res, err := h.supabaseClient.UploadImage(ctx, req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"url": res.PublicUrl})
}