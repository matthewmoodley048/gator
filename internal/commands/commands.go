package internal

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"
	config "github.com/matthewmoodley048/gator/internal/config"
	"github.com/matthewmoodley048/gator/internal/database"
)

type State struct {
	DB  *database.Queries
	Cfg *config.Config
}

type Command struct {
	Name string
	Args []string
}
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
type Commands struct {
	Cmds map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
	validCommand := c.Cmds[cmd.Name]
	if validCommand == nil {
		return errors.New("command not found")
	}

	return validCommand(s, cmd)
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	if ctx == nil {
		return nil, errors.New("net/http: nil Context")
	}
	_, err := url.Parse(feedURL)
	if err != nil {
		return nil, err
	}

	feed := RSSFeed{}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		fmt.Println("error creating request:", err)
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")
	client := http.Client{}

	res, err := client.Do(req)
	if err != nil {
		fmt.Println("error making request:", err)
		return nil, err
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, err
	}
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i, item := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		feed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}
	return &feed, nil
}

func HandlerAgg(s *State, cmd Command) error {
	res, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	fmt.Printf("%v", res)
	return nil
}

func HandlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("name and url cannot be empty")
	}
	if len(cmd.Args) == 1 {
		return errors.New("url cannot be empty")
	}

	arg := database.AddFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
		Url:       cmd.Args[1],
		UserID:    user.ID,
	}

	res, err := s.DB.AddFeed(context.Background(), arg)
	if err != nil {
		return err
	}

	follow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    arg.ID,
		UserID:    user.ID,
	}

	res1, err := s.DB.CreateFeedFollow(context.Background(), follow)
	if err != nil {
		return err
	}

	fmt.Printf("%v %v", res, res1)
	return nil
}

func HandlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("url cannot be empty")
	}

	feed, err := s.DB.GetFeed(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	arg := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    user.ID,
	}

	res, err := s.DB.CreateFeedFollow(context.Background(), arg)
	if err != nil {
		return err
	}
	fmt.Printf("%v", res)
	return nil
}

func HandlerUnFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("url cannot be empty")
	}
	arg := database.RemoveFeedFollowParams{
		Url:  cmd.Args[0],
		Name: user.Name,
	}

	err := s.DB.RemoveFeedFollow(context.Background(), arg)
	if err != nil {
		return err
	}

	return nil
}

func scrapeFeeds(s *State) error {
	feedToFetch, err := s.DB.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.DB.MarkFeedFetched(context.Background(), feedToFetch.ID)
	if err != nil {
		return err
	}
	feed, e := fetchFeed(context.Background(), feedToFetch.Url)
	if e != nil {
		return e
	}

	for _, feedItem := range feed.Channel.Item {
		fmt.Printf("*%s\n", feedItem.Title)
		item := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Url:         feedItem.Link,
			Title:       feedItem.Title,
			Description: sql.NullString{String: feedItem.Description, Valid: feedItem.Description != ""},
			PublishedAt: sql.NullString{String: feedItem.PubDate, Valid: feedItem.Description != ""},
			FeedID:      feedToFetch.ID,
		}

		err = s.DB.CreatePost(context.Background(), item)
		if err != nil {
			return err
		}
	}
	return nil
}

func HandlerBrowse(s *State, cmd Command) error {
	limit := 2
	if len(cmd.Args) > 0 {
		val, e := strconv.Atoi(cmd.Args[0])
		if e != nil {
			return e
		}
		limit = val
	}

	feeds, err := s.DB.GetPostsForUser(context.Background(), int32(limit))
	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		fmt.Printf("no posts found.")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("*%s %s %s\n", feed.Title, feed.Url, feed.Description.String)
	}
	return nil
}

func HandlerScrapeFeeds(s *State, cmd Command) error {
	if len(cmd.Args) <= 0 {
		return errors.New("no request rate specified")
	}
	fetchRate, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}
	ticker := time.NewTicker(fetchRate)
	fmt.Printf("Collecting feeds every %d", fetchRate)
	err = scrapeFeeds(s)
	if err != nil {
		return err
	}
	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

func (c *Commands) Register(name string, f func(*State, Command) error) {
	c.Cmds[name] = f
}

func HandlerReset(s *State, cmd Command) error {
	err := s.DB.DeleteUsers(context.Background())
	if err != nil {
		return err
	}

	err = config.UpdateConfig(*s.Cfg)
	if err != nil {
		return err
	}

	fmt.Printf("All users deleted successfully")
	return nil
}

func HandlerFetchAllFeeds(s *State, cmd Command) error {
	feeds, err := s.DB.GetAllFeedsAndUserNames(context.Background())
	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		fmt.Printf("no feeds found.")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("*%s %s %s\n", feed.Name, feed.Url, feed.Name_2)
	}
	return nil
}

func HandlerFollowing(s *State, cmd Command, user database.User) error {
	feeds, err := s.DB.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		fmt.Printf("no feeds found.")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("*%s\n", feed)
	}
	return nil
}

func HandlerGetUsers(s *State, cmd Command) error {
	users, err := s.DB.GetUsers(context.Background())
	if err != nil {
		return err
	}

	err = config.UpdateConfig(*s.Cfg)
	if err != nil {
		return err
	}
	if len(users) == 0 {
		fmt.Printf("no users found.")
		return nil
	}
	for _, user := range users {
		if user.Name == s.Cfg.UserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("name cannot be empty")
	}
	name := cmd.Args[0]
	arg := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	}

	user, err := s.DB.CreateUser(context.Background(), arg)
	if err != nil {
		return err
	}

	s.Cfg.UserName = user.Name
	err = config.UpdateConfig(*s.Cfg)
	if err != nil {
		return err
	}

	fmt.Printf("User was created: %s", user)
	return nil
}

func HandlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("please enter a username")
	}
	user, err := s.DB.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	s.Cfg.UserName = user.Name
	err = config.UpdateConfig(*s.Cfg)
	if err != nil {
		return err
	}
	fmt.Printf("User %s has been set", cmd.Args[0])
	return nil
}

func MiddlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		user, err := s.DB.GetUser(context.Background(), s.Cfg.UserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}
