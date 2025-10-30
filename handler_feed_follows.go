package main
 
import (
	"fmt"
	"context"
	"time"
	"github.com/dribze/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollows (s *state, cmd command, user database.User) error {
	
	if len(cmd.Args) != 1 {
		return fmt.Errorf("unexpected args, expected <url>")
	}

	url := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("couldn't get feed: %w", err)
	}
	
	ff, err := s.db.CreateFeedFollows(context.Background(), database.CreateFeedFollowsParams{
		ID:				uuid.New(),
		CreatedAt:		time.Now().UTC(),
		UpdatedAt:		time.Now().UTC(),
		UserID:			user.ID,
		FeedID:			feed.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to create feed follows row")
	}
	fmt.Println("created feed follows row")
	fmt.Printf("user: %s\n", ff.UserName)
	fmt.Printf("feed: %s\n", ff.FeedName)
	return nil
}

func handlerListFeedFollows( s *state, cmd command, user database.User) error{ 
	ffs, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for _, ff := range ffs {
		fmt.Printf("%s\n", ff.FeedName)
	}
	return nil
}

func handlerUnfollow( s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.Name)
	}
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't delete feed follow: %w", err)
	}

	fmt.Printf("%s unfollowed successfully!\n", feed.Name)
	return nil
}