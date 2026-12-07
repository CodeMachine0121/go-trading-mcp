package controller

import (
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

var gzipWriterPool = sync.Pool{
	New: func() any {
		writer, _ := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
		return writer
	},
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gzipWriter    *gzip.Writer
	headerWritten bool
}

func (writer *gzipResponseWriter) WriteHeader(statusCode int) {
	if statusCode >= 100 && statusCode < 200 {
		writer.ResponseWriter.WriteHeader(statusCode)
		return
	}
	if writer.headerWritten {
		return
	}
	writer.headerWritten = true

	header := writer.Header()
	contentType := strings.ToLower(strings.TrimSpace(header.Get("Content-Type")))
	shouldSkip := statusCode == http.StatusNoContent ||
		statusCode == http.StatusNotModified ||
		header.Get("Content-Encoding") != "" ||
		strings.HasPrefix(contentType, "text/event-stream")

	if !shouldSkip {
		header.Del("Content-Length")
		header.Set("Content-Encoding", "gzip")
		pooledWriter := gzipWriterPool.Get().(*gzip.Writer)
		pooledWriter.Reset(writer.ResponseWriter)
		writer.gzipWriter = pooledWriter
	}

	writer.ResponseWriter.WriteHeader(statusCode)
}

func (writer *gzipResponseWriter) Write(data []byte) (int, error) {
	if !writer.headerWritten {
		if writer.Header().Get("Content-Type") == "" {
			writer.Header().Set("Content-Type", http.DetectContentType(data))
		}
		writer.WriteHeader(http.StatusOK)
	}

	if writer.gzipWriter != nil {
		return writer.gzipWriter.Write(data)
	}

	return writer.ResponseWriter.Write(data)
}

func (writer *gzipResponseWriter) Flush() {
	if !writer.headerWritten {
		writer.WriteHeader(http.StatusOK)
	}
	if writer.gzipWriter != nil {
		_ = writer.gzipWriter.Flush()
	}
	if flusher, ok := writer.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (writer *gzipResponseWriter) Unwrap() http.ResponseWriter {
	return writer.ResponseWriter
}

// CompressGzip wraps next with transparent HTTP gzip response compression.
//
// It always adds Vary: Accept-Encoding and only compresses when the request accepts
// gzip with positive quality (excluding gzip;q=0). Compression is deferred until the
// response status and headers are committed so SSE streams (text/event-stream),
// already-encoded bodies, HEAD requests, and bodyless status codes (1xx, 204, 304)
// pass through untouched.
func CompressGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		hasVaryAcceptEncoding := false
		for _, varyHeader := range responseWriter.Header().Values("Vary") {
			for _, token := range strings.Split(varyHeader, ",") {
				if strings.EqualFold(strings.TrimSpace(token), "Accept-Encoding") {
					hasVaryAcceptEncoding = true
					break
				}
			}
			if hasVaryAcceptEncoding {
				break
			}
		}
		if !hasVaryAcceptEncoding {
			responseWriter.Header().Add("Vary", "Accept-Encoding")
		}

		if request.Method == http.MethodHead {
			next.ServeHTTP(responseWriter, request)
			return
		}

		acceptsGzip := false
		for _, headerValue := range request.Header.Values("Accept-Encoding") {
			for _, part := range strings.Split(headerValue, ",") {
				segments := strings.Split(strings.TrimSpace(part), ";")
				if len(segments) == 0 || !strings.EqualFold(strings.TrimSpace(segments[0]), "gzip") {
					continue
				}

				quality := 1.0
				validQuality := true
				for _, param := range segments[1:] {
					key, value, hasEquals := strings.Cut(strings.TrimSpace(param), "=")
					if !hasEquals || !strings.EqualFold(strings.TrimSpace(key), "q") {
						continue
					}
					parsedQuality, parseError := strconv.ParseFloat(strings.TrimSpace(value), 64)
					if parseError != nil {
						validQuality = false
						break
					}
					quality = parsedQuality
				}

				if validQuality && quality > 0 && quality <= 1 {
					acceptsGzip = true
				} else {
					acceptsGzip = false
				}
			}
		}

		if !acceptsGzip {
			next.ServeHTTP(responseWriter, request)
			return
		}

		wrappedWriter := &gzipResponseWriter{ResponseWriter: responseWriter}
		defer func() {
			if wrappedWriter.gzipWriter != nil {
				_ = wrappedWriter.gzipWriter.Close()
				wrappedWriter.gzipWriter.Reset(io.Discard)
				gzipWriterPool.Put(wrappedWriter.gzipWriter)
			}
		}()

		next.ServeHTTP(wrappedWriter, request)
	})
}
