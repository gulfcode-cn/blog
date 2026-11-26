package main

import (
	"bytes"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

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

// saveContributionCalendar 在同一事务中更新账号同步信息和贡献日记录。
func (app *application) saveContributionCalendar(login string, calendar ContributionCalendar, from, to time.Time) error {
	if from.After(to) {
		return errors.New("contribution range starts after it ends")
	}
	// 请求使用 UTC，两端的日期都在范围内；即使跨周，也要连续核对零贡献日。
	expected := from.UTC().Truncate(24 * time.Hour)
	endExclusive := to.UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)
	tx, err := app.db.Begin()
	if err != nil {
		return fmt.Errorf("begin contribution calendar sync: %w", err)
	}
	defer tx.Rollback()

	if login != "gulfcode-cn" { // 当前只同步博客作者的账号。
		return errors.New("unsupported GitHub login")
	}

	var coveredFrom, coveredThrough string
	from_format := from.UTC().Format(time.DateOnly)
	to_format := to.UTC().Format(time.DateOnly)
	err = tx.QueryRow(`
		SELECT covered_from, covered_through
		FROM contribution_calendar
		WHERE login = ?
	`, login).Scan(&coveredFrom, &coveredThrough)

	if err == nil {
		if coveredFrom > to_format || from_format > coveredThrough {
			return errors.New("contribution date ranges are disconnected")
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read contribution coverage: %w", err)
	}

	if _, err := tx.Exec(`
		INSERT INTO contribution_calendar (login, synced_at, covered_from, covered_through)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(login)
		DO UPDATE SET synced_at = excluded.synced_at,
		covered_from = MIN(contribution_calendar.covered_from, excluded.covered_from),
		covered_through = MAX(contribution_calendar.covered_through, excluded.covered_through)
		`, login, time.Now().Unix(), from_format, to_format); err != nil {
		return fmt.Errorf("save contribution calendar metadata: %w", err)
	}

	for _, week := range calendar.ContributionWeeks {
		for _, day := range week.ContributionDays {
			if expected.Equal(endExclusive) {
				return fmt.Errorf("unexpected contribution day %q after end of range", day.Date)
			}
			if want := expected.Format(time.DateOnly); day.Date != want {
				return fmt.Errorf("expected contribution day %s, got %q", want, day.Date)
			}
			expected = expected.AddDate(0, 0, 1)
			if day.ContributionCount != 0 {
				if _, err := tx.Exec(`
					INSERT INTO day (contributor_login, date, contribution_count, contribution_level)
					VALUES (?, ?, ?, ?)
					ON CONFLICT (contributor_login, date) DO UPDATE
					SET contribution_count = ?, contribution_level = ?
					`, login, day.Date, day.ContributionCount, day.ContributionLevel,
					day.ContributionCount, day.ContributionLevel,
				); err != nil {
					return fmt.Errorf("save contribution day %s: %w", day.Date, err)
				}
			} else {
				if _, err := tx.Exec(`
						DELETE FROM day WHERE contributor_login = ? AND date = ?
					`, login, day.Date); err != nil {
					return fmt.Errorf("delete contribution day %s: %w", day.Date, err)
				}
			}
		}
	}

	if !expected.Equal(endExclusive) {
		return fmt.Errorf("missing contribution day %s at end of range", expected.Format(time.DateOnly))
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit contribution calendar sync: %w", err)
	}
	return nil
}

// syncContributionCalendar 首次从 initialFrom 开始，之后重查最后一个已覆盖日。
func (app *application) syncContributionCalendar(token, login string, initialFrom time.Time) error {
	from := initialFrom.UTC().Truncate(24 * time.Hour)
	var coveredThrough string
	err := app.db.QueryRow(`
		SELECT covered_through FROM contribution_calendar WHERE login = ?
	`, login).Scan(&coveredThrough)
	if err == nil {
		from, err = time.Parse(time.DateOnly, coveredThrough)
		if err != nil {
			return fmt.Errorf("parse last covered contribution date: %w", err)
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read last covered contribution date: %w", err)
	}
	to := time.Now().UTC()
	return app.syncOverYear(from, to, login, token)
}

func (app *application) dailySyncCalendar(token, login string) error {
	var lastSyncedAt int64
	firstCommitDate := time.Date(2025, 10, 17, 0, 0, 0, 0, time.UTC)
	err := app.db.QueryRow(`
		SELECT synced_at FROM contribution_calendar WHERE login = ?
	`, login).Scan(&lastSyncedAt)
	if err == nil {
		nextSyncTime := time.Unix(lastSyncedAt, 0).Add(24 * time.Hour)
		wait := time.Until(nextSyncTime)
		if wait > 0 {
			time.Sleep(wait)
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read last contribution sync time: %w", err)
	}
	return app.syncContributionCalendar(token, login, firstCommitDate)
}

func (app *application) syncOverYear(from, to time.Time, login, token string) error {
	if from.After(to) {
		return errors.New("contribution range starts after it ends")
	}
	chunkEnd := from.AddDate(0, 1, 0)
	for from.Before(to) {
		if to.Before(chunkEnd) {
			chunkEnd = to
		}
		calendar, err := fetchContributionCalendar(token, login, from, chunkEnd)
		if err != nil {
			return fmt.Errorf("fetch contribution batch: %w", err)
		}
		if err := app.saveContributionCalendar(login, calendar, from, chunkEnd); err != nil {
			return fmt.Errorf("save contribution batch: %w", err)
		}
		from = chunkEnd
		chunkEnd = from.AddDate(0, 1, 0)
	}
	return nil
}

func (app *application) runCalendarSync(token, login string) error {
	maxAttempts := 5
	count := 0
	for {
		var err error
		if count == 0 {
			err = app.dailySyncCalendar(token, login)
		} else {
			err = app.syncContributionCalendar(token, login, time.Date(2025, 10, 17, 0, 0, 0, 0, time.UTC))
		}
		if err != nil {
			count++
			if count == maxAttempts {
				log.Printf("stopping GitHub calendar sync after %d consecutive failures: %v", count, err)
				break
			}
			log.Printf("GitHub calendar sync: %v", err)
			time.Sleep(15 * time.Minute)
		} else {
			count = 0
		}
	}
	return errors.New("GitHub calendar sync stopped after repeated failures")
}

// fetchGithubRepositories 只有在读完所有页后才返回仓库列表。
func fetchGithubRepositories(login string) ([]repository, error) {
	endpoint := fmt.Sprintf("https://api.github.com/users/%s/repos?type=owner&per_page=100", url.PathEscape(login))
	client := &http.Client{Timeout: 20 * time.Second}
	repositories := make([]repository, 0)
	seen := make(map[string]bool)
	for endpoint != "" {
		if !strings.HasPrefix(endpoint, "https://api.github.com/") {
			return nil, errors.New("unexpected GitHub repository pagination URL")
		}
		if seen[endpoint] {
			return nil, errors.New("GitHub repository pagination returned a repeated URL")
		}
		seen[endpoint] = true
		page, next, err := fetchRepositoryPage(client, endpoint)
		if err != nil {
			return nil, err
		}
		repositories = append(repositories, page...)
		endpoint = next
	}
	return repositories, nil
}

func fetchRepositoryPage(client *http.Client, endpoint string) ([]repository, string, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", fmt.Errorf("create GitHub repository request: %w", err)
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("send GitHub repository request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("list GitHub repositories: HTTP %d", response.StatusCode)
	}
	var repositories []repository
	decodeErr := json.UnmarshalRead(response.Body, &repositories)
	if decodeErr != nil {
		return nil, "", fmt.Errorf("decode GitHub response (HTTP %s): %w", response.Status, decodeErr)
	}
	if repositories == nil {
		return nil, "", errors.New("GitHub repository list is null")
	}
	return repositories, nextPageURL(response.Header), nil
}

var nextPagePattern = regexp.MustCompile(`(?i)<([^<>]+)>\s*;\s*rel\s*=\s*"next"`)

// GitHub 的 Link 可包含 prev、next、first 和 last，且可能分成多行。
func nextPageURL(header http.Header) string {
	for _, link := range header.Values("Link") {
		if match := nextPagePattern.FindStringSubmatch(link); match != nil {
			return match[1]
		}
	}
	return ""
}

// saveRepositories 保存该账号成功读完的全部公开仓库；传入空列表会清理该账号的旧记录。
func (app *application) saveRepositories(repositories []repository, login string) error {
	tx, err := app.db.Begin()
	if err != nil {
		return fmt.Errorf("begin GitHub repository sync: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
		SELECT id
		FROM repository
		WHERE login = ?
	`, login)
	if err != nil {
		return fmt.Errorf("query stored GitHub repositories for %q: %w", login, err)
	}
	oldIDs := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan stored GitHub repository ID: %w", err)
		}
		oldIDs[id] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read stored GitHub repositories for %q: %w", login, err)
	}
	for _, repository := range repositories {
		createdAt := repository.CreatedAt.Unix()
		_, err := tx.Exec(`
			INSERT INTO repository (id, login, name, html_url, created_at, description, language)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE
			SET name = excluded.name, html_url = excluded.html_url, created_at = excluded.created_at, description = excluded.description, language = excluded.language
			`, repository.ID, login, repository.Name, repository.HTMLURL, createdAt, repository.Description, repository.Language,
		)
		if err != nil {
			return fmt.Errorf("save GitHub repository %q: %w", repository.Name, err)
		}
		delete(oldIDs, repository.ID)
	}
	for id := range oldIDs {
		if _, err := tx.Exec(`
			DELETE FROM repository WHERE id = ?
		`, id); err != nil {
			return fmt.Errorf("remove missing GitHub repository %d: %w", id, err)
		}
	}

	return tx.Commit()
}

func (app *application) syncRepositories(login string) error {
	// 从抓取到保存按次执行，防止先发后到的旧列表覆盖较新的结果。
	app.repositorySyncMu.Lock()
	defer app.repositorySyncMu.Unlock()

	repositories, err := fetchGithubRepositories(login)
	if err != nil {
		return fmt.Errorf("fetch repositories for %q: %w", login, err)
	}
	if err := app.saveRepositories(repositories, login); err != nil {
		return fmt.Errorf("save repositories for %q: %w", login, err)
	}
	return nil
}
