package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/wungjyan/mblog/server/storage"
)

var allowedMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	"image/gif":  true,
}

type UploadHandler struct {
	Storage      storage.Storage
	MaxSizeBytes int64
}

func (h *UploadHandler) Upload(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid multipart form"})
		return
	}

	files := form.File["file"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no files uploaded"})
		return
	}
	if len(files) > 9 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "too many files, max 9"})
		return
	}

	urls := make([]string, 0, len(files))
	for _, fh := range files {
		if fh.Size > h.MaxSizeBytes {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("file %s exceeds size limit of %dMB", fh.Filename, h.MaxSizeBytes>>20),
			})
			return
		}

		contentType := fh.Header.Get("Content-Type")
		if contentType == "" {
			contentType = mime.TypeByExtension(filepath.Ext(fh.Filename))
		}
		fmt.Println("contentType===", contentType)
		// 只保留 type/subtype，丢弃 boundary 等参数
		mediaType, _, _ := mime.ParseMediaType(contentType)
		fmt.Println("mediaType===", mediaType)
		if !allowedMIME[mediaType] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("file type %s is not allowed", mediaType),
			})
			return
		}

		key, err := generateKey(filepath.Ext(fh.Filename))
		fmt.Println("key===", key)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate file key"})
			return
		}

		f, err := fh.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
			return
		}
		defer f.Close()

		url, err := h.Storage.Upload(c.Request.Context(), key, f, mediaType)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload file"})
			return
		}
		urls = append(urls, url)
	}

	c.JSON(http.StatusOK, gin.H{"urls": urls})
}

func generateKey(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b) + ext, nil
}
