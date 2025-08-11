package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func FetchURL(url string) (string, error) {
    client := http.Client{
        Timeout: 10 * time.Second, // max time to fetch url
    }

    resp, err := client.Get(url)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("error: status %d en %s", resp.StatusCode, url)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }

    return string(body), nil
}