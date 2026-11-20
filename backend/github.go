package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ContributionDay struct {
	Date              string `json:"date"`
	ContributionCount int    `json:"contributionCount"`
	ContributionLevel string `json:"contributionLevel"`
}

type ContributionWeek struct {
	ContributionDays []ContributionDay `json:"contributionDays"`
}

type ContributionCalendar struct {
	TotalContributions int                `json:"totalContributions"`
	ContributionWeeks  []ContributionWeek `json:"weeks"`
}

type ContributionsCollection struct {
	ContributionCalendar ContributionCalendar `json:"contributionCalendar"`
}

type User struct {
	Login                   string                  `json:"login"`
	ContributionsCollection ContributionsCollection `json:"contributionsCollection"`
}

type Data struct {
	User *User `json:"user"`
}

type jsonData struct {
	Message string `json:"message"` // HTTP 错误的 JSON 正文可能包含顶层 message。
	Data    Data   `json:"data"`
	Errors  []struct {
		Message string `json:"message"` // GraphQL 查询可以返回多条错误。
	} `json:"errors"`
}

func fetchGithubLogin(token string) (string, error) {
	requestBody := `{"query":"query { viewer { login } }"}`
	req, err := http.NewRequest(http.MethodPost, "https://api.github.com/graphql", strings.NewReader(requestBody))
	if err != nil {
		return "", fmt.Errorf("create GitHub request: %w", err)
	}
	req.Header.Set("Content-type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("send GitHub request: %w", err)
	}
	defer resp.Body.Close()

	var responseBody struct {
		Message string `json:"message"`
		Data    struct {
			Viewer struct {
				Login string `json:"login"`
			} `json:"viewer"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	decodeErr := json.UnmarshalRead(resp.Body, &responseBody)
	var messages []string
	if resp.StatusCode != http.StatusOK {
		// 即使网关返回 HTML 或空正文，HTTP 状态也足以报告失败。
		if decodeErr != nil {
			return "", fmt.Errorf("GitHub returned %s", resp.Status)
		}
		messages = append(messages, resp.Status)
		if responseBody.Message != "" {
			messages = append(messages, responseBody.Message)
		}
	} else if decodeErr != nil {
		return "", fmt.Errorf("decode GitHub response: %w", decodeErr)
	}
	for _, issue := range responseBody.Errors {
		messages = append(messages, issue.Message)
	}
	if len(messages) > 0 {
		return "", fmt.Errorf("GitHub query failed: %s", strings.Join(messages, "; "))
	}
	if responseBody.Data.Viewer.Login == "" {
		return "", fmt.Errorf("GitHub response is missing the viewer login")
	}
	return responseBody.Data.Viewer.Login, nil
}

func fetchContributionCalendar(token, login string, from, to time.Time) (ContributionCalendar, error) {
	query := `
		query($login: String!, $from: DateTime!, $to: DateTime!) {
			user(login: $login) {
				login
				contributionsCollection(from: $from, to: $to) {
					contributionCalendar {
						totalContributions
						weeks {
							contributionDays {
								date
								contributionCount
								contributionLevel
							}
						}
					}
				}
			}
		}
	`

	dataBody, err := json.Marshal(
		map[string]any{
			"query": query,
			"variables": map[string]string{
				"login": login,
				"from":  from.UTC().Format(time.RFC3339),
				"to":    to.UTC().Format(time.RFC3339),
			},
		},
	)
	if err != nil {
		return ContributionCalendar{}, fmt.Errorf("encode GitHub contribution query: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.github.com/graphql", bytes.NewReader(dataBody))
	if err != nil {
		return ContributionCalendar{}, fmt.Errorf("create GitHub request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := http.Client{
		Timeout: 20 * time.Second,
	}

	response, err := client.Do(req)
	if err != nil {
		return ContributionCalendar{}, fmt.Errorf("send GitHub request: %w", err)
	}
	defer response.Body.Close()
	var responseData jsonData
	decodeErr := json.UnmarshalRead(response.Body, &responseData)
	if decodeErr != nil {
		return ContributionCalendar{}, fmt.Errorf("decode GitHub response (HTTP %s): %w", response.Status, decodeErr)
	}
	errorMessage := []string{response.Status}
	if response.StatusCode != http.StatusOK && responseData.Message != "" {
		errorMessage = append(errorMessage, responseData.Message)
	}
	for _, issue := range responseData.Errors {
		errorMessage = append(errorMessage, issue.Message)
	}
	if response.StatusCode != http.StatusOK || len(responseData.Errors) > 0 {
		return ContributionCalendar{}, fmt.Errorf("GitHub contribution query failed: %s", strings.Join(errorMessage, "; "))
	}
	if responseData.Data.User == nil {
		return ContributionCalendar{}, fmt.Errorf("GitHub response is missing user %q", login)
	}
	contributionCalendar := responseData.Data.User.ContributionsCollection.ContributionCalendar
	if len(contributionCalendar.ContributionWeeks) == 0 {
		return ContributionCalendar{}, fmt.Errorf("GitHub contribution calendar has no weeks")
	}
	return contributionCalendar, nil
}
