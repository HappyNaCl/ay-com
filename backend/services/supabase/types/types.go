package types

type SupabaseService interface {
	UploadImage(fileData []byte , folderPath string, contentType string) (string, error)
	DeleteImage(folderPath string) error
}