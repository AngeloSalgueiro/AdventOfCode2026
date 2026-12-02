package utils

import (
	"fmt"
	"net/http"
	"os"
)

func DataFetcher(url string) (*http.Response, error) {

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	session := os.Getenv("AOC_SESSION")
	req.AddCookie(&http.Cookie{Name: "session", Value: session})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("unexpected status: %s", resp.Status))
	}

	return resp, nil
}
