package main

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/hamstersnore/blog-aggregator/internal/constants"
	"github.com/hamstersnore/blog-aggregator/internal/database"
	"github.com/hamstersnore/blog-aggregator/internal/models"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return errors.New("Invalid number of arguments")
	}

	fmt.Printf("Collecting feeds every %s\n", cmd.arguments[0])
	duration, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return err
	}

	ticker := time.NewTicker(duration)

	for range ticker.C {
		scrapeFeeds(s)
	}

	return nil
}

func getFeedAndPrint(context context.Context, url string) error {
	rss_feed, err := fetchFeed(context, constants.URL_RSS_FEED)
	if err != nil {
		return err
	}
	printFeed(rss_feed)
	return nil
}

func printFeed(rss_feed *models.RSSFeed) {
	fmt.Println(html.UnescapeString(rss_feed.Channel.Title))
	fmt.Println(rss_feed.Channel.Link)
	fmt.Println(html.UnescapeString(rss_feed.Channel.Description))
	for i := range rss_feed.Channel.Item {
		e := rss_feed.Channel.Item[i]
		fmt.Printf("%v ---------------------------------------\n", e.PubDate)
		fmt.Printf("[%s]\ncl", html.UnescapeString(e.Title))
		fmt.Println(e.Link)
		fmt.Println(html.UnescapeString(e.Description))
		fmt.Println("*******************************************")
	}
}

func fetchFeed(ctx context.Context, feedUrl string) (*models.RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedUrl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("User-Agent", "gator")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if err != nil {
		return nil, err
	}
	var rss_feed models.RSSFeed
	if err := xml.Unmarshal(data, &rss_feed); err != nil {
		return nil, err
	}
	return &rss_feed, nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	ctx := context.Background()

	if len(cmd.arguments) != 2 {
		return errors.New("Wrong number of arguments")
	}

	name := cmd.arguments[0]
	url := cmd.arguments[1]
	now := time.Now()

	param := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}
	feed, err := s.db.CreateFeed(ctx, param)
	if err != nil {
		return err
	}

	fmt.Printf("%+v", feed)

	new_command := command{
		name:      "follow",
		arguments: []string{url},
	}
	return handlerFollow(s, new_command, user)
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for i := range feeds {
		fmt.Println("-------------------------------------------------")
		fmt.Printf("Name: %s\n", feeds[i].Name)
		fmt.Printf("URL: %s\n", feeds[i].Url)
		fmt.Printf("Creator: %s\n", feeds[i].Username)
		fmt.Println("-------------------------------------------------")
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	url := cmd.arguments[0]
	ctx := context.Background()

	feed, err := s.db.GetFeedByUrl(ctx, url)
	if err != nil {
		return err
	}
	now := time.Now()
	param := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	result, err := s.db.CreateFeedFollow(context.Background(), param)
	if err != nil {
		return err
	}
	if len(result) > 1 {
		return errors.New("Invalid result on creation")
	}
	fmt.Printf("Feed name: %s\n", result[0].FeedName)
	fmt.Printf("Logged in user: %s\n", result[0].UserName)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	url := cmd.arguments[0]
	ctx := context.Background()

	feed, err := s.db.GetFeedByUrl(ctx, url)
	if err != nil {
		return err
	}

	param := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err = s.db.DeleteFeedFollow(context.Background(), param)

	return err
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	result, err := s.db.GetFeedFollowsForUSer(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Println("Feeds:")
	for i := range result {
		e := result[i]
		fmt.Printf("- %s\n", e.FeedName)
	}
	return nil
}

func scrapeFeeds(s *state) error {
	ctx := context.Background()
	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(ctx, feed.ID)
	feedModel, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return err
	}
	for i := range feedModel.Channel.Item {
		fmt.Println(feedModel.Channel.Item[i].Title)
	}
	return nil
}
