package main

import (
	"context"
	"fmt"
	"github.com/eschalburg/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	fmt.Println("Handling follow command")

	// feed, err := s.db.GetFeed(s.ctx, cmd.args[0])
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Error getting feed: %v", err)
	}

	feed_follow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Error creating feed follow: %v", err)
	}
	feedName := ""
	if feed.Name.Valid {
		feedName = feed.Name.String
	}
	fmt.Printf("Created feed follow to %+s for user %+s\n", feedName, user.Name)
	fmt.Printf(" this joins feed ID %s with user ID %s\n", feed_follow.FeedID.String(), feed_follow.UserID.String())
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	fmt.Println("Handling following command")

	feeds, err := s.db.GetFeedFollowsByUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Error getting feeds: %v", err)
	}
	fmt.Printf("%s is following these feeds:\n", user.Name)
	for _, feed := range feeds {
		feedName := ""
		if feed.Name.Valid {
			feedName = feed.Name.String
		}
		fmt.Printf("Following feed: %s\n", feedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {	
	fmt.Println("Handling unfollow command")

	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Error getting feed: %v", err)
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Error deleting feed follow: %v", err)
	}

	feedName := ""
	if feed.Name.Valid {
		feedName = feed.Name.String
	}
	fmt.Printf("Deleted feed follow to %+s for user %+s\n", feedName, user.Name)
	return nil
}