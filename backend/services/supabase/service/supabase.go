package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/HappyNaCl/tpa-web/backend/services/supabase/types"
	"go.uber.org/zap"
)

var (
	ErrSupabaseRequestFailed = errors.New("supabase request failed")
	ErrSupabaseBucketMissing = errors.New("missing SUPABASE_BUCKET environment variable")
	ErrSupabaseUrlMissing = errors.New("missing SUPABASE_URL environment variable")
	ErrSupabaseKeyMissing  = errors.New("missing SUPABASE_KEY environment variable")	
)

type SupabaseService struct {}

func NewSupabaseService() types.SupabaseService {
	return &SupabaseService{}
}

func (s *SupabaseService) UploadImage(fileData []byte , path string, contentType string) (string, error) {
	supabaseUrl := os.Getenv("SUPABASE_PROJECT_URL")
	if supabaseUrl == "" {
		return "", ErrSupabaseUrlMissing
	}

	supabaseKey := os.Getenv("SUPABASE_API_KEY")
	if supabaseKey == "" {
		return "", ErrSupabaseKeyMissing
	}

	supabaseBucket := os.Getenv("SUPABASE_BUCKET_NAME")
	if supabaseBucket == "" {
		return "", ErrSupabaseBucketMissing
	}

	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", supabaseUrl, supabaseBucket, path)

	supabaseReq, err := http.NewRequest("POST", url, bytes.NewReader(fileData))
	if err != nil {
		return "", err
	}
	supabaseReq.Header.Set("Authorization", "Bearer "+supabaseKey)
	supabaseReq.Header.Set("Content-Type", contentType)

	client := &http.Client{}
	resp, err := client.Do(supabaseReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	_, err = io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			zap.L().Sugar().Errorf("Failed to read response body: %v", err)
		}
		bodyString := string(bodyBytes)
		zap.L().Sugar().Errorf("Error: %s\n", bodyString)
		return "", ErrSupabaseRequestFailed
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", supabaseUrl, supabaseBucket, path)

	return publicURL, nil
}

func (s *SupabaseService) DeleteImage(publicUrl string) error {
	supabaseUrl := os.Getenv("SUPABASE_PROJECT_URL")
	if supabaseUrl == "" {
		return ErrSupabaseUrlMissing
	}

	supabaseKey := os.Getenv("SUPABASE_API_KEY")
	if supabaseKey == "" {
		return ErrSupabaseKeyMissing
	}

	supabaseBucket := os.Getenv("SUPABASE_BUCKET_NAME")
	if supabaseBucket == "" {
		return ErrSupabaseBucketMissing
	}

	zap.L().Sugar().Infof("%s", publicUrl)

	url, err := publicToInternalURL(publicUrl)
	if err != nil {
		return err
	}

	supabaseReq, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	supabaseReq.Header.Set("Authorization", "Bearer "+supabaseKey)

	client := &http.Client{}
	resp, err := client.Do(supabaseReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			zap.L().Sugar().Errorf("Failed to read response body: %v", err)
		}
		bodyString := string(bodyBytes)
		zap.L().Sugar().Errorf("Error: %s\n", bodyString)
		return ErrSupabaseRequestFailed
	}

	return nil
}

func publicToInternalURL(publicURL string) (string, error) {
	zap.L().Sugar().Infof("Converting public URL to internal URL: %s", publicURL)
	const publicSegment = "/storage/v1/object/public/"
	const internalSegment = "/storage/v1/object/"

	if !strings.Contains(publicURL, publicSegment) {
		return "", fmt.Errorf("invalid Supabase public URL")
	}

	return strings.Replace(publicURL, publicSegment, internalSegment, 1), nil
}
