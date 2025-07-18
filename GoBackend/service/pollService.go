package service

import (
	"fmt"
	"io"
	"net/http"
)

type PollService struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

// Constructor-like function
func NewPollService(baseURL, token string) *PollService {
	return &PollService{
		BaseURL: baseURL,
		Token:   token,
		Client:  &http.Client{},
	}
}

// Method to fetch polls
func (ps *PollService) FetchPolls() (string, error) {
	req, err := http.NewRequest("GET", ps.BaseURL+"/polls/", nil)
	if err != nil {
		return "", fmt.Errorf("request creation failed: %v", err)
	}

	req.Header.Add("X-Internal-Token", ps.Token)
	req.Header.Add("Accept", "application/json")

	resp, err := ps.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch from Django API: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}

	return string(body), nil
}
