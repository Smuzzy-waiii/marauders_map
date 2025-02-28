package utils

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func CheckNginxPage(url string) (bool, error) {
	resp, err := http.Get(url)
	if err != nil {
		return false, fmt.Errorf("failed to reach the URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("failed to read response body: %w", err)
	}

	nginxSignature := "Welcome to nginx!"
	return strings.Contains(string(body), nginxSignature), nil
}
