package httpgzip

import (
	"compress/gzip"
	"io"
	"net/http"
	"slices"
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
	gzipWriter      *gzip.Writer
	isHeaderWritten bool
}

func (writer *gzipResponseWriter) WriteHeader(statusCode int) {
	if statusCode >= 100 && statusCode < 200 {
		writer.ResponseWriter.WriteHeader(statusCode)
		return
	}
	if writer.isHeaderWritten {
		return
	}
	writer.isHeaderWritten = true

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
	if !writer.isHeaderWritten {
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
	if !writer.isHeaderWritten {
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

// acceptedEncodings are the values of the Accept-Encoding headers of one request.
type acceptedEncodings []string

// IncludeGzip is whether gzip is named with a quality above 0 and at most 1. Named more than once, the last one counts.
func (e acceptedEncodings) IncludeGzip() bool {
	isIncluded := false
	for encoding := range strings.SplitSeq(strings.Join(e, ","), ",") {
		name, parameters, _ := strings.Cut(encoding, ";")
		if strings.EqualFold(strings.TrimSpace(name), "gzip") {
			quality := encodingParameters(parameters).Quality()
			isIncluded = quality > 0 && quality <= 1
		}
	}

	return isIncluded
}

// encodingParameters are what follows the name of one encoding: "q=0.5".
type encodingParameters string

// Quality is 1 when none is given and 0 when it cannot be read.
func (p encodingParameters) Quality() float64 {
	quality := 1.0
	for parameter := range strings.SplitSeq(string(p), ";") {
		name, value, hasValue := strings.Cut(parameter, "=")
		if !hasValue || !strings.EqualFold(strings.TrimSpace(name), "q") {
			continue
		}
		parsedQuality, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return 0
		}
		quality = parsedQuality
	}

	return quality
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
		varyNames := strings.Split(strings.Join(responseWriter.Header().Values("Vary"), ","), ",")
		if !slices.ContainsFunc(varyNames, func(name string) bool {
			return strings.EqualFold(strings.TrimSpace(name), "Accept-Encoding")
		}) {
			responseWriter.Header().Add("Vary", "Accept-Encoding")
		}

		if request.Method == http.MethodHead ||
			!acceptedEncodings(request.Header.Values("Accept-Encoding")).IncludeGzip() {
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
