package traq

import (
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	sdk "github.com/traPtitech/go-traq"
)

const traqAPIURL = "https://q-dev.trapti.tech/api/v3"

type Channel struct {
	ID   string
	Name string
}

type Message struct {
	Username  string
	Content   string
	CreatedAt time.Time
}

func Login(ctx context.Context, username, password string) (*sdk.APIClient, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}

	cfg := sdk.NewConfiguration()
	cfg.UserAgent = "traq-tui"
	cfg.Servers = sdk.ServerConfigurations{{URL: traqAPIURL}}
	cfg.HTTPClient = &http.Client{Jar: jar, Timeout: 15 * time.Second}
	client := sdk.NewAPIClient(cfg)
	credentials := sdk.NewPostLoginRequest(username, password)
	resp, err := client.AuthenticationAPI.Login(ctx).PostLoginRequest(*credentials).Execute()
	if err != nil {
		return nil, apiError("login", resp, err)
	}
	return client, nil
}

func apiError(action string, resp *http.Response, err error) error {
	if resp != nil && resp.StatusCode >= 400 {
		return fmt.Errorf("%s: HTTP %d", action, resp.StatusCode)
	}
	return fmt.Errorf("%s: %w", action, err)
}

func GetChannels(ctx context.Context, client *sdk.APIClient) ([]Channel, error) {
	list, resp, err := client.ChannelAPI.GetChannels(ctx).Execute()
	if err != nil {
		return nil, apiError("fetch channels", resp, err)
	}

	byID := make(map[string]sdk.Channel, len(list.Public))
	for _, ch := range list.Public {
		byID[ch.Id] = ch
	}

	channels := make([]Channel, 0, len(list.Public))
	for _, ch := range list.Public {
		path := []string{ch.Name}
		for id := ch.GetParentId(); id != "" && len(path) < len(byID); {
			parent, ok := byID[id]
			if !ok {
				break
			}
			path = append(path, parent.Name)
			id = parent.GetParentId()
		}
		slices.Reverse(path)
		channels = append(channels, Channel{ID: ch.Id, Name: "#" + strings.Join(path, "/")})
	}
	return channels, nil
}

func GetMessages(ctx context.Context, client *sdk.APIClient, channelID string) ([]Message, error) {
	raw, resp, err := client.ChannelAPI.GetMessages(ctx, channelID).Limit(10).Order("desc").Execute()
	if err != nil {
		return nil, apiError("fetch messages", resp, err)
	}
	if len(raw) == 0 {
		return nil, nil
	}

	users, resp, err := client.UserAPI.GetUsers(ctx).IncludeSuspended(true).Execute()
	if err != nil {
		return nil, apiError("fetch usernames", resp, err)
	}
	names := make(map[string]string, len(users))
	for _, user := range users {
		names[user.Id] = user.Name
	}

	slices.Reverse(raw)
	messages := make([]Message, 0, len(raw))
	for _, msg := range raw {
		name := names[msg.UserId]
		if name == "" {
			name = "unknown"
		}
		messages = append(messages, Message{
			Username:  name,
			Content:   ansi.Strip(msg.Content),
			CreatedAt: msg.CreatedAt.Local(),
		})
	}
	return messages, nil
}
