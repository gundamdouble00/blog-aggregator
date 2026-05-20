package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gundamdouble00/blog-aggregator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return errors.New("`follow`: command takes only one argument")
	}

	ctx := context.Background()

	feedURL := cmd.args[0]
	currentFeedID, err := s.db.GetFeedID(ctx, feedURL)
	if err != nil {
		return fmt.Errorf("couldn't get feed's id: %w", err)
	}

	feedFollow, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    currentFeedID,
	})
	if err != nil {
		return fmt.Errorf("couldn't create new feed follow: %w", err)
	}

	fmt.Printf("Feed's name: %s\n", feedFollow.FeedName)
	fmt.Printf("Current user: %s\n", feedFollow.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return errors.New("`following`: command must not have nay arguments")
	}

	ctx := context.Background()
	followings, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("couldn't get follow for user: %w", err)
	}

	for _, following := range followings {
		fmt.Printf("Name: %s\n", following.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return errors.New("`unfollow`: command must have only one argument")
	}

	feedURL := cmd.args[0]
	ctx := context.Background()
	feedID, err := s.db.GetFeedID(ctx, feedURL)
	if err != nil {
		return fmt.Errorf("couldn't get feed url: %w", err)
	}

	if err = s.db.UnfollowFeed(ctx, database.UnfollowFeedParams{
		UserID: user.ID, FeedID: feedID,
	}); err != nil {
		return fmt.Errorf("couldn't unfollow feed: %w", err)
	}

	return nil
}

func handlerBrowse(s *state, cmd command) error {
	if len(cmd.args) > 1 {
		return errors.New("`browse`: command must have one or no argument")
	}

	limit, err := 2, error(nil)
	if len(cmd.args) == 1 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return errors.New("argument's value must be an integer")
		}
	}

	if limit < 1 {
		return errors.New("argument's value must be greater than 0")
	}

	ctx := context.Background()
	userID, err := s.db.GetUserID(ctx, s.cfg.CurrentUsrName)
	if err != nil {
		return fmt.Errorf("couldn't get user id: %w", err)
	}

	posts, err := s.db.GetPostsForUser(ctx, database.GetPostsForUserParams{
		UserID: userID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("Title: %v\n", post.Title)
		fmt.Printf("URL: %v\n", post.Url)
		fmt.Printf("Published: %q\n\n", post.PublishedAt)
	}

	return nil
}
