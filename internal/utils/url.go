package utils

import (
	"net/url"
	"strings"
)

func ValidateURL(rawURL string) error {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return err
	}

	if parsedURL.Scheme == "" {
		return url.Error{Op: "parse", URL: rawURL, Err: url.ErrInvalid}
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return url.Error{Op: "parse", URL: rawURL, Err: url.ErrInvalid}
	}

	if parsedURL.Host == "" {
		return url.Error{Op: "parse", URL: rawURL, Err: url.ErrInvalid}
	}

	return nil
}

func NormalizeURL(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	
	// Add http:// if no scheme
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	return rawURL
}

