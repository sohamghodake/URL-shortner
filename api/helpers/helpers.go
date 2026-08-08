package helpers

import (
	"os"
	"strings"
)

func EnforceHTTPS(url string) string {
	if url[:7] != "https://" {
		return "https://" + url
	}
	return url
}

func RemoveDomainError(url string) bool {

	if url == os.Getenv("DOMAIN") {
		return false
	}

	newURL := strings.Replace(url, "https://", "", 1)
	newURL = strings.Replace(newURL, "http://", "", 1)
	newURL = strings.Replace(newURL, "www.", "", 1)
	newURl = strings.Split(newURL, "/")[0]

	if newURL == os.Getenv("DOMAIN") {
		return false
	}

	return true
}
