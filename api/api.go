package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Repository struct {
	Name string `json:"name"`
}

type Payload struct {
	Action string `json:"action"`
}

type Event struct {
	Type      string     `json:"type"`
	Repo      Repository `json:"repo"`
	Payload   Payload    `json:"payload"`
	CreatedAt time.Time  `json:"created_at"`
}

func checkStatusCode(i int) error {
	switch i {
	case http.StatusNotFound:
		return fmt.Errorf("user not found")
	case http.StatusNotModified:
		return fmt.Errorf("no new events")
	case http.StatusForbidden:
		return fmt.Errorf("api limit reached")
	case http.StatusServiceUnavailable:
		return fmt.Errorf("service unavailable, please try again later")
	}
	return nil
}

func Init(args []string) {
	username := args[1]
	events, err := GetGitHubEvents(username)
	if err != nil {
		fmt.Printf("Error: %s", err)
		return
	}
	PrintEvents(events)
}

func GetGitHubEvents(username string) ([]Event, error) {
	resp, err := http.Get("https://api.github.com/users/" + username + "/events")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	err = checkStatusCode(resp.StatusCode)
	if err != nil {
		return nil, err
	}

	var events []Event

	err = json.NewDecoder(resp.Body).Decode(&events)
	if err != nil {
		return nil, err
	}

	return events, nil
}

func PrintEvents(events []Event) {
	for _, event := range events {
		date := event.CreatedAt.Format("2006/01/02")
		fmt.Printf("%s - ", date)
		switch event.Type {
		case "WatchEvent":
			fmt.Printf("starred %s", event.Repo.Name)
		case "PushEvent":
			fmt.Printf("pushed to %s", event.Repo.Name)
		case "CreateEvent":
			fmt.Printf("created repo: %s", event.Repo.Name)
		case "PullRequestEvent":
			fmt.Printf("%s a pull request in %s", event.Payload.Action, event.Repo.Name)
		case "IssueCommentEvent":
			fmt.Printf("%s a comment on an issue in %s", event.Payload.Action, event.Repo.Name)
		case "IssuesEvent":
			fmt.Printf("%s an issue in %s", event.Payload.Action, event.Repo.Name)
		default:
			fmt.Printf("%s %s in %s", event.Type, event.Repo.Name, event.Payload.Action)
		}
		fmt.Print("\n")
	}
}
