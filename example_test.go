package gerrit_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	gerrit "github.com/rufics/go-gerrit"
)

// ExampleNew shows constructing a hardened client and listing projects.
func ExampleNew() {
	c, err := gerrit.New("https://gerrit.example.com",
		gerrit.WithBasicAuth("svc-bot", os.Getenv("GERRIT_HTTP_TOKEN")),
		gerrit.WithRetry(gerrit.RetryPolicy{MaxAttempts: 4, BaseDelay: 200 * time.Millisecond, MaxDelay: 5 * time.Second}),
		gerrit.WithRateLimit(20, 40),
		gerrit.WithLogger(slog.Default()),
	)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	projects, err := c.Projects().List(ctx, gerrit.ProjectListOptions{Type: "ALL"})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(projects))
}

// ExampleIsNotFound shows sentinel-based error handling.
func ExampleIsNotFound() {
	c, _ := gerrit.New("https://gerrit.example.com", gerrit.WithBasicAuth("u", "p"))

	_, err := c.Changes().Get(context.Background(), "does-not-exist")
	switch {
	case err == nil:
		fmt.Println("found")
	case gerrit.IsNotFound(err): // equivalently errors.Is(err, gerrit.ErrNotFound)
		fmt.Println("not found")
	case errors.Is(err, gerrit.ErrUnauthorized):
		fmt.Println("check credentials")
	default:
		fmt.Println("error:", err)
	}
}

// ExampleChangesService_SetReview posts a +2 Code-Review with a comment.
func ExampleChangesService_SetReview() {
	c, _ := gerrit.New("https://gerrit.example.com", gerrit.WithBasicAuth("u", "p"))

	_, err := c.Changes().SetReview(context.Background(), "myproject~main~I1234", "current", gerrit.ReviewInput{
		Message: "Looks good to me.",
		Labels:  map[string]int{"Code-Review": 2},
	})
	if err != nil {
		panic(err)
	}
}
