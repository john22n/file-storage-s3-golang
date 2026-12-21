package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (cfg apiConfig) ensureAssetsDir() error {
	if _, err := os.Stat(cfg.assetsRoot); os.IsNotExist(err) {
		return os.Mkdir(cfg.assetsRoot, 0o755)
	}
	return nil
}

func getAssetPath(videoID string, mediaType string) string {
	ext := mediaTypeToExt(mediaType)
	return fmt.Sprintf("%s%s", videoID, ext)
}

func getCFURL(assetKey string) string {
	cfURL := os.Getenv("S3_CF_DISTRO")
	return fmt.Sprintf("%s/%s", cfURL, assetKey)
}

func (cfg apiConfig) getAssetDiskPath(assetPath string) string {
	return filepath.Join(cfg.assetsRoot, assetPath)
}

func (cfg apiConfig) getAssetURL(assetPath string) string {
	return fmt.Sprintf("http://localhost:%s/assets/%s", cfg.port, assetPath)
}

func (cfg apiConfig) getAwsURL(assetKey string) string {
	butcketName := os.Getenv("S3_BUCKET")
	region := os.Getenv("S3_REGION")
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", butcketName, region, assetKey)
}

func mediaTypeToExt(mediaType string) string {
	parts := strings.Split(mediaType, "/")
	if len(parts) != 2 {
		return ".bin"
	}
	return "." + parts[1]
}

func (cfg apiConfig) getBucketKey(mediaType, directory, videoID string) string {
	butcketName := os.Getenv("S3_BUCKET")
	bucketKeyString := fmt.Sprintf("%s,%s/%s", butcketName, directory, getAssetPath(videoID, mediaType))
	return bucketKeyString
}
