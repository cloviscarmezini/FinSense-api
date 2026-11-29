package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"

	"finsense-api/internal/utils"
)

const maxCompressedBodyBytes int64 = 32 << 20 // 32 MB

type gzipReadCloser struct {
	gz  *gzip.Reader
	raw io.Closer
}

func (g *gzipReadCloser) Read(p []byte) (int, error) {
	return g.gz.Read(p)
}

func (g *gzipReadCloser) Close() error {
	errGz := g.gz.Close()
	errRaw := g.raw.Close()
	if errGz != nil {
		return errGz
	}
	return errRaw
}

// GzipRequestDecompress transparently decompresses gzip-encoded request bodies.
func GzipRequestDecompress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && strings.Contains(strings.ToLower(r.Header.Get("Content-Encoding")), "gzip") {
			limited := io.LimitReader(r.Body, maxCompressedBodyBytes)
			gz, err := gzip.NewReader(limited)
			if err != nil {
				utils.RespondWithError(w, http.StatusBadRequest, utils.ErrBadRequest, "Corpo gzip inválido.", nil)
				return
			}
			r.Body = &gzipReadCloser{gz: gz, raw: r.Body}
			r.Header.Del("Content-Encoding")
			r.Header.Del("Content-Length")
			r.ContentLength = -1
		}
		next.ServeHTTP(w, r)
	})
}
