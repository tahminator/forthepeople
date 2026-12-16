package service

import (
	"bytes"
	"net/http"
	"strings"
	"unicode/utf8"
)

const PlainTextType = "text/plain; charset=utf-8"

var pdfMagic = []byte("%PDF-")

var previewMediaTypes = map[string]string{
	"video/mp4":       "video/mp4",
	"video/webm":      "video/webm",
	"application/ogg": "application/ogg",
	"audio/mpeg":      "audio/mpeg",
	"audio/wave":      "audio/wav",
}

func SniffPreviewType(data []byte) string {
	if imageType := SniffImageType(data); imageType != "" {
		return imageType
	}

	if bytes.HasPrefix(data, pdfMagic) {
		return "application/pdf"
	}

	detected, _, _ := strings.Cut(http.DetectContentType(data), ";")

	if mediaType, ok := previewMediaTypes[detected]; ok {
		return mediaType
	}

	if utf8.Valid(data) && bytes.IndexByte(data, 0) < 0 {
		return PlainTextType
	}

	return ""
}
