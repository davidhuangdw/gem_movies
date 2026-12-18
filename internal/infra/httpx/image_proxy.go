package httpx

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	DoubanReferer   = "https://movie.douban.com/"
	DoubanUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

// NewImageProxyHandler returns a Gin handler that proxies Douban image URLs
// with the required Referer/User-Agent headers and basic host validation.
func NewImageProxyHandler(timeout time.Duration) gin.HandlerFunc {
	client := &http.Client{Timeout: timeout}

	return func(c *gin.Context) {
		rawURL := c.Query("url")
		parsed, err := url.Parse(rawURL)
		if err != nil || !strings.HasSuffix(parsed.Hostname(), "doubanio.com") {
			c.Status(http.StatusBadRequest)
			return
		}
		if parsed.Hostname() == "img9.doubanio.com" {
			parsed.Host = "img1.doubanio.com"
			rawURL = parsed.String()
		}

		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, rawURL, nil)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		req.Header.Set("Referer", DoubanReferer)
		req.Header.Set("User-Agent", DoubanUserAgent)

		resp, err := client.Do(req)
		if err != nil {
			c.Status(http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		ct := resp.Header.Get("Content-Type")
		if ct == "" {
			ct = "image/jpeg"
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.DataFromReader(resp.StatusCode, resp.ContentLength, ct, resp.Body, nil)
	}
}
