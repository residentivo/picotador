package youtube

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// Client wraps the YouTube API client
type Client struct {
	service *youtube.Service
	apiKey  string
}

// Channel represents a YouTube channel
type Channel struct {
	ID              string
	Title           string
	Description     string
	PlaylistID      string
	ShortsPlaylistID string
}

// Video represents a YouTube video
type Video struct {
	ID            string
	Title         string
	Description   string
	PublishedAt   time.Time
	Duration      int // in seconds
	ThumbnailURL  string
	ViewCount     int64
	LikeCount     int64
}

// PlaylistItem represents a video in a playlist
type PlaylistItem struct {
	VideoID    string
	Title      string
	Position   int
	PlaylistID string
}

// NewClient creates a new YouTube API client
func NewClient(apiKey, tokenFile string) (*Client, error) {
	ctx := context.Background()
	
	var opts []option.ClientOption
	if apiKey != "" {
		opts = append(opts, option.WithAPIKey(apiKey))
	}
	
	// If token file exists, use OAuth2
	if tokenFile != "" {
		// Token handling will be done separately
	}
	
	service, err := youtube.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("create youtube service: %w", err)
	}
	
	return &Client{
		service: service,
		apiKey:  apiKey,
	}, nil
}

// NewClientWithOAuth creates a new YouTube API client with OAuth2 credentials
func NewClientWithOAuth(ctx context.Context, clientID, clientSecret, redirectURL, tokenFile string) (*Client, error) {
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes: []string{
			youtube.YoutubeForceSslScope,
			youtube.YoutubeUploadScope,
			youtube.YoutubeReadonlyScope,
		},
		Endpoint: google.Endpoint,
	}
	
	// Load token from file
	token, err := loadToken(tokenFile)
	if err != nil {
		return nil, fmt.Errorf("load token: %w", err)
	}
	
	client := config.Client(ctx, token)
	
	service, err := youtube.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("create youtube service: %w", err)
	}
	
	return &Client{
		service: service,
	}, nil
}

// GetChannel gets channel information by channel ID
func (c *Client) GetChannel(ctx context.Context, channelID string) (*Channel, error) {
	call := c.service.Channels.List([]string{"snippet", "contentDetails"}).Id(channelID)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("get channel: %w", err)
	}
	
	if len(response.Items) == 0 {
		return nil, fmt.Errorf("channel not found: %s", channelID)
	}
	
	item := response.Items[0]
	playlistID := ""
	if item.ContentDetails != nil && item.ContentDetails.RelatedPlaylists != nil {
		playlistID = item.ContentDetails.RelatedPlaylists.Uploads
	}
	
	return &Channel{
		ID:          item.Id,
		Title:       item.Snippet.Title,
		Description: item.Snippet.Description,
		PlaylistID:  playlistID,
	}, nil
}

// GetChannelVideos gets all videos from a channel's uploads playlist
func (c *Client) GetChannelVideos(ctx context.Context, playlistID string, maxResults int64) ([]*Video, error) {
	var videos []*Video
	pageToken := ""
	
	for {
		call := c.service.PlaylistItems.List([]string{"snippet", "contentDetails"}).
			PlaylistId(playlistID).
			MaxResults(maxResults).
			PageToken(pageToken)
		
		response, err := call.Do()
		if err != nil {
			return nil, fmt.Errorf("get playlist items: %w", err)
		}
		
		// Get video details for each item
		videoIDs := make([]string, len(response.Items))
		for i, item := range response.Items {
			videoIDs[i] = item.ContentDetails.VideoId
		}
		
		videoDetails, err := c.getVideoDetails(ctx, videoIDs)
		if err != nil {
			return nil, err
		}
		
		videos = append(videos, videoDetails...)
		
		pageToken = response.NextPageToken
		if pageToken == "" || int64(len(videos)) >= maxResults {
			break
		}
	}
	
	if int64(len(videos)) > maxResults {
		videos = videos[:maxResults]
	}
	
	return videos, nil
}

// getVideoDetails gets detailed information for multiple videos
func (c *Client) getVideoDetails(ctx context.Context, videoIDs []string) ([]*Video, error) {
	if len(videoIDs) == 0 {
		return []*Video{}, nil
	}
	
	call := c.service.Videos.List([]string{"snippet", "contentDetails", "statistics"}).Id(videoIDs...)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("get video details: %w", err)
	}
	
	var videos []*Video
	for _, item := range response.Items {
		duration := parseDuration(item.ContentDetails.Duration)
		
		videos = append(videos, &Video{
			ID:           item.Id,
			Title:        item.Snippet.Title,
			Description:  item.Snippet.Description,
			PublishedAt:  parseTime(item.Snippet.PublishedAt),
			Duration:     duration,
			ThumbnailURL: getBestThumbnail(item.Snippet.Thumbnails),
			ViewCount:    item.Statistics.ViewCount,
			LikeCount:    item.Statistics.LikeCount,
		})
	}
	
	return videos, nil
}

// CreatePlaylist creates a new playlist
func (c *Client) CreatePlaylist(ctx context.Context, title, description string) (string, error) {
	playlist := &youtube.Playlist{
		Snippet: &youtube.PlaylistSnippet{
			Title:       title,
			Description: description,
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: "public",
		},
	}
	
	call := c.service.Playlists.Insert([]string{"snippet", "status"}, playlist)
	response, err := call.Do()
	if err != nil {
		return "", fmt.Errorf("create playlist: %w", err)
	}
	
	return response.Id, nil
}

// GetPlaylist gets a playlist by ID
func (c *Client) GetPlaylist(ctx context.Context, playlistID string) (*youtube.Playlist, error) {
	call := c.service.Playlists.List([]string{"snippet"}).Id(playlistID)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("get playlist: %w", err)
	}
	
	if len(response.Items) == 0 {
		return nil, fmt.Errorf("playlist not found: %s", playlistID)
	}
	
	return response.Items[0], nil
}

// AddVideoToPlaylist adds a video to a playlist
func (c *Client) AddVideoToPlaylist(ctx context.Context, playlistID, videoID string) error {
	playlistItem := &youtube.PlaylistItem{
		Snippet: &youtube.PlaylistItemSnippet{
			PlaylistId: playlistID,
			ResourceId: &youtube.ResourceId{
				Kind:    "youtube#video",
				VideoId: videoID,
			},
		},
	}
	
	call := c.service.PlaylistItems.Insert([]string{"snippet"}, playlistItem)
	_, err := call.Do()
	if err != nil {
		return fmt.Errorf("add video to playlist: %w", err)
	}
	
	return nil
}

// UploadVideo uploads a video to YouTube
func (c *Client) UploadVideo(ctx context.Context, filePath, title, description string, playlistID string) (string, error) {
	// This is a simplified version - in reality you'd use resumable upload
	// For now, we'll return an error indicating this needs implementation
	return "", fmt.Errorf("video upload not implemented - use youtube-upload or similar tool")
}

// SearchPlaylists searches for playlists by title
func (c *Client) SearchPlaylists(ctx context.Context, query string) ([]*youtube.Playlist, error) {
	call := c.service.Playlists.List([]string{"snippet"}).Mine(true).MaxResults(50)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("search playlists: %w", err)
	}
	
	var playlists []*youtube.Playlist
	for _, item := range response.Items {
		if contains(item.Snippet.Title, query) {
			playlists = append(playlists, item)
		}
	}
	
	return playlists, nil
}

// FindOrCreateShortsPlaylist finds or creates a shorts playlist for a channel
func (c *Client) FindOrCreateShortsPlaylist(ctx context.Context, channelTitle, prefix string) (string, error) {
	playlistTitle := prefix + channelTitle
	
	// Search existing playlists
	playlists, err := c.SearchPlaylists(ctx, playlistTitle)
	if err != nil {
		return "", err
	}
	
	for _, p := range playlists {
		if p.Snippet.Title == playlistTitle {
			return p.Id, nil
		}
	}
	
	// Create new playlist
	return c.CreatePlaylist(ctx, playlistTitle, "Shorts gerados automaticamente pelo Picotador")
}

// Helper functions

func parseDuration(duration string) int {
	// Parse ISO 8601 duration (PT#M#S or PT#H#M#S)
	// Simplified implementation
	return 0 // TODO: implement proper parsing
}

func parseTime(timeStr string) time.Time {
	t, _ := time.Parse(time.RFC3339, timeStr)
	return t
}

func getBestThumbnail(thumbnails map[string]*youtube.Thumbnail) string {
	// Prefer maxres, then high, then medium, then default
	for _, key := range []string{"maxres", "high", "medium", "default"} {
		if thumb, ok := thumbnails[key]; ok {
			return thumb.Url
		}
	}
	return ""
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func loadToken(tokenFile string) (*oauth2.Token, error) {
	// TODO: implement token loading from file
	return nil, fmt.Errorf("token loading not implemented")
}

func saveToken(tokenFile string, token *oauth2.Token) error {
	// TODO: implement token saving to file
	return nil
}

// GetAuthURL returns the OAuth2 authorization URL
func GetAuthURL(clientID, redirectURL string) string {
	config := &oauth2.Config{
		ClientID:     clientID,
		RedirectURL:  redirectURL,
		Scopes: []string{
			youtube.YoutubeForceSslScope,
			youtube.YoutubeUploadScope,
			youtube.YoutubeReadonlyScope,
		},
		Endpoint: google.Endpoint,
	}
	return config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
}

// ExchangeCode exchanges an authorization code for a token
func ExchangeCode(ctx context.Context, clientID, clientSecret, redirectURL, code string) (*oauth2.Token, error) {
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes: []string{
			youtube.YoutubeForceSslScope,
			youtube.YoutubeUploadScope,
			youtube.YoutubeReadonlyScope,
		},
		Endpoint: google.Endpoint,
	}
	return config.Exchange(ctx, code)
}