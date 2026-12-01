package traq

import (
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"slices"
	"time"

	"github.com/traPtitech/go-traq"
)

const traqAPIURL = "https://q-dev.trapti.tech/api/v3"

func Login(ctx context.Context, username, password string) (*traq.APIClient, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}

	cfg := traq.NewConfiguration()
	cfg.UserAgent = "traq-tui"
	cfg.Servers = traq.ServerConfigurations{{URL: traqAPIURL}}
	cfg.HTTPClient = &http.Client{Jar: jar, Timeout: 15 * time.Second}
	client := traq.NewAPIClient(cfg)
	credentials := traq.NewPostLoginRequest(username, password)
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

func GetChannels(ctx context.Context, client *traq.APIClient) ([]traq.Channel, error) {
	list, resp, err := client.ChannelAPI.GetChannels(ctx).Execute()
	if err != nil {
		return nil, apiError("fetch channels", resp, err)
	}
	return list.Public, nil
}

func GetMessages(ctx context.Context, client *traq.APIClient, channelID string) ([]traq.Message, error) {
	messages, resp, err := client.ChannelAPI.GetMessages(ctx, channelID).Limit(10).Order("desc").Execute()
	if err != nil {
		return nil, apiError("fetch messages", resp, err)
	}
	slices.Reverse(messages)
	return messages, nil
}

func GetUsernames(ctx context.Context, client *traq.APIClient) (map[string]string, error) {
	users, resp, err := client.UserAPI.GetUsers(ctx).IncludeSuspended(true).Execute()
	if err != nil {
		return nil, apiError("fetch usernames", resp, err)
	}

	names := make(map[string]string, len(users))
	for _, user := range users {
		names[user.Id] = user.Name
	}
	return names, nil
}
