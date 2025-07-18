package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Poll struct {
	ID       int    `json:"id"`
	Question string `json:"question"`
	PubDate  string `json:"pub_date"`
}

type PollService struct {
	BaseURL string
	Token   string
	Client  *http.Client
}
type Choice struct {
	ChoiceText string `json:"choice_text"`
	Votes      int    `json:"votes"`
}

type PollResponse struct {
	LatestQuestions []Poll `json:"latest_questions"`
}

func NewPollService(baseURL, token string) *PollService {
	return &PollService{
		BaseURL: baseURL,
		Token:   token,
		Client:  &http.Client{},
	}
}

func (ps *PollService) FetchPolls() ([]Poll, error) {
	req, err := http.NewRequest("GET", ps.BaseURL+"/polls/", nil)
	if err != nil {
		return nil, fmt.Errorf("request creation failed: %v", err)
	}

	req.Header.Add("X-Internal-Token", ps.Token)
	req.Header.Add("Accept", "application/json")

	resp, err := ps.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch from Django API: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	var pollResp PollResponse
	if err := json.Unmarshal(body, &pollResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
	}

	return pollResp.LatestQuestions, nil

	// return pollResp.LatestQuestions, nil
}
