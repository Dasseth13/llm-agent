package main

import (
	"context"
	"database/sql"
	"fmt"
	"html"
	"time"
	"strconv"
	"log"
	"strings"

	"github.com/google/uuid"

	"github.com/Dasseth13/goGator/internal/database"
	xmlFetch "github.com/Dasseth13/goGator/internal/fetch"
)

func handlerFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("not enough arguments; name and url required\n")
	}

	if len(cmd.args) == 1 {
		return fmt.Errorf("not enough arguments; url required\n")
	}

	feedName := cmd.args[0]
	feedUrl := cmd.args[1]

	db := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedUrl,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), db)
	if err != nil {
		return fmt.Errorf("There was an error creating the feed %v\n", err)
	}

	fmt.Printf("Feed's id is: %v\n", feed.ID)
	fmt.Printf("Feed created at: %v\n", feed.CreatedAt)
	fmt.Printf("Feed's name is: %v\n", feed.Name)
	fmt.Printf("Feed's url is: %v\n", feed.Url)
	fmt.Printf("Feed created by user id: %v", feed.UserID)

	ff := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	follow, err := s.db.CreateFeedFollow(context.Background(), ff)
	if err != nil {
		return fmt.Errorf("Error creating follow record: %v", err)
	}

	if follow.FeedID == feed.ID && follow.UserID == user.ID {
		fmt.Println("Feed follow created for feed %v by user %v", follow.FeedName, follow.UserName)
	}

	return nil
}

func handlerGetFeed(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("an error occurred retreiving feeds: %v\n", err)
	}

	for _, feed := range feeds {
		fmt.Printf("* %s\n", feed.Name)
		if feed.UserName.Valid {
			fmt.Printf("* %v\n", feed.UserName.String)
		}
		fmt.Printf("* %s\n", feed.Url)
	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("you must have a url argument")
	}

	url := cmd.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error getting feed: %v", err)
	}

	db := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feed_follow, err := s.db.CreateFeedFollow(context.Background(), db)
	if err != nil {
		return fmt.Errorf("An error occurred creating a follow record: %v", err)
	}
	fmt.Printf("* User: %v\n", feed_follow.UserName)
	fmt.Printf("* Feed: %v\n", feed_follow.FeedName)

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("you must have a url argument")
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}

	db := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.DeleteFeedFollow(context.Background(), db)
	if err != nil {
		return err
	}

	return nil
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	db := database.MarkFeedFetchedParams{
		ID:        feed.ID,
		UpdatedAt: time.Now(),
	}

	err = s.db.MarkFeedFetched(context.Background(), db)
	if err != nil {
		return err
	}

	data, err := xmlFetch.FeedFetch(context.Background(), feed.Url)
	if err != nil {
		return err
	}


	for _, datum := range data.Channel.Item {
		pubTime := sql.NullTime {
			Valid: datum.PubDate != "",
		}

		if pubTime.Valid {
			pubat, err := time.Parse(time.RFC1123Z, html.UnescapeString(datum.PubDate))
			if err != nil {
				fmt.Printf("Could not parse time %v", err)
				pubTime.Valid = false
			} else {
				pubTime.Time = pubat
			}
		}

		nullDesc := sql.NullString{
			Valid:  html.UnescapeString(datum.Description) != "",
		}

		if nullDesc.Valid {
			nullDesc.String = html.UnescapeString(datum.Description)
		}


		newPost := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       html.UnescapeString(datum.Title),
			Url:         datum.Link,
			FeedID:      feed.ID,
		}

		if nullDesc.Valid {
			newPost.Description = nullDesc
		}

		if pubTime.Valid {
			newPost.PublishedAt = pubTime
		}

		post, err := s.db.CreatePost(context.Background(), newPost)
		if err != nil {
		    if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				log.Println("Duplicate post found, skipping")
		        continue // Ignore duplicates and move to the next item
		    }
		    // Any other error is unexpected, so log or handle it
		    log.Printf("Couldn't create post: %v", err)
		    continue
		}
		fmt.Printf("\t* %v\n", post.Title)

	}

	return nil
}

func handlerBrowse(s * state, cmd command, user database.User) error {
	var l int32

	if len(cmd.args) > 0 {
		limit, err := strconv.ParseInt(cmd.args[0], 10, 32)
		l = int32(limit)
		if err != nil {
			return err
		}
	} else {
		l = 2
	}

	db := database.GetPostsForUserParams{
		Name: user.Name,
		Limit: l,
	}

	posts, err := s.db.GetPostsForUser(context.Background(), db)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("Title: \n\t* %v\n", html.UnescapeString(post.Title))
	}

	return nil
}
