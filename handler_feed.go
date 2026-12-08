package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/eschalburg/gator/internal/database"
	"github.com/lib/pq"
	"html"
	"io"
	"net/http"
	"strconv"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func handlerFeed(s *state, cmd command) error {
	// Example feed handler logic
	fmt.Println("Handling feed command")

	var feedInterval time.Duration

	if (len(cmd.args) == 0) {
		return fmt.Errorf("Feed fetch interval is required")
	} 

	feedInterval, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("Invalid interval: %v", err)
	}	

	if err := scrapeFeeds(s, feedInterval.String()); err != nil {
		return err
	}

	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("failed to create request")
	}

	client := &http.Client{}

	req.Header.Set("User-Agent", "GatorBot/0.1")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	fmt.Println("Fetched feed content:", resp.Body)
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	feed := &RSSFeed{}
	err = xml.Unmarshal(content, feed)
	if err != nil {
		return nil, err
	}

	// Unescape title and description for the channel and each item
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return feed, nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return errors.New("usage: addfeed <name> <url>")
	}
	name := cmd.args[0]
	url := cmd.args[1]
	return AddFeed(s, url, name, user)
}

func AddFeed(s *state, url, name string, user database.User) error {
	fmt.Printf("Adding feed: url=%s, name=%s, userID=%s\n", url, name, user.ID)

	createParams := database.CreateFeedParams{
		Url:    url,
		Name:   sql.NullString{String: name, Valid: true},
		UserID: user.ID,
	}
	feed, err := s.db.CreateFeed(context.Background(), createParams)
	if err != nil {
		fmt.Printf("Error creating feed: %v\n", err)
		return err
	}
	fmt.Printf("Created feed: %+v\n", feed)

	// Create feed follow record
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		fmt.Printf("Error creating feed follow: %v\n", err)
		return err
	}	
	
	return nil
}

func handlerGetFeeds(s *state, cmd command) error {
	fmt.Println("Getting list of feeds...")
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		feedName := ""
		if feed.Name.Valid {
			feedName = feed.Name.String
		}
		// Get username from the user ID
		fmt.Println("Fetching user for feed:", feedName)
		user, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("Feed: %+s: %s created by %s\n", feedName, feed.Url, user.Name)
	}
	return nil
}

func scrapeFeeds(s *state, interval string) error {
	feedInterval, err := time.ParseDuration(interval)
	if err != nil {
		return fmt.Errorf("Invalid interval: %v", err)
	}
	fmt.Printf("Scraping feeds every %v...\n", feedInterval)

	ticker := time.NewTicker(feedInterval)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		fmt.Println("Tick: fetching next feed...")
		feed, err := s.db.GetNextFeedToFetch(context.Background(), feedInterval.Microseconds())
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Println("No feeds to fetch")
			continue
		} else if err != nil {
			return fmt.Errorf("Error getting next feed to fetch: %v", err)
		}

		fmt.Printf("Fetching feed: %+v\n", feed)
		feeds, err := fetchFeed(context.Background(), feed.Url)
		if err != nil {
			return fmt.Errorf("Error fetching feed: %v", err)
		}

		for _, feedItem := range feeds.Channel.Item {
			fmt.Printf("Fetched feed item: %+v\n", feedItem.Title)

			// Store post in the database
			// Parse the published timestamp, if possible
			parsedPublish := sql.NullTime{}
			if t, parseErr := time.Parse(time.RFC1123Z, feedItem.PubDate); parseErr == nil {
				parsedPublish = sql.NullTime{Time: t, Valid: true}
			} else {
				fmt.Println("Could not parse publish date:", feedItem.PubDate)
				parsedPublish = sql.NullTime{Valid: false}
			}

			_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
				FeedID:      feed.ID,
				Title:       feedItem.Title,
				Url:         feedItem.Link,
				PublishedAt: parsedPublish,
			})
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				fmt.Println("Post already exists, skipping:", feedItem.Link)
			} else if err != nil {
				return fmt.Errorf("Error storing post: %v", err)
			}
		}
		// Mark the feed as fetched
		err = s.db.MarkFeedAsFetched(context.Background(), feed.ID)
		if err != nil {
			return fmt.Errorf("Error marking feed as fetched: %v", err)
		}
	}
}

func browse(s *state, limit int32, user database.User) error {
	if limit == 0 {
		limit = 2
	}

	posts, err := s.db.GetPostsByUserID(context.Background(), database.GetPostsByUserIDParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		return fmt.Errorf("Error fetching posts: %v", err)
	}
	for _, post := range posts {
		fmt.Printf("Post: %+v\n", post)
	}
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := int32(0)
	if len(cmd.args) > 0 {
		if l, err := strconv.Atoi(cmd.args[0]); err == nil {
			limit = int32(l)
		}
	}
	return browse(s, limit, user)
}
