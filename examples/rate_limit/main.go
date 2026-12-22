package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// Send several text messages in a row. The bot echoes them at most once
// per second across all chats. This is an example rate, not a Telegram quota.
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	s := &sender{interval: time.Second}
	b, err := bot.New(os.Getenv("EXAMPLE_TELEGRAM_BOT_TOKEN"),
		// One synchronous worker keeps sends in order and bounds the backlog.
		bot.WithWorkers(1),
		bot.WithNotAsyncHandlers(),
		bot.WithDefaultHandler(s.echo),
	)
	if err != nil {
		log.Fatal(err)
	}

	b.Start(ctx)
}

// Only the single worker above accesses the sender.
type sender struct {
	interval time.Duration
	next     time.Time
}

func (s *sender) echo(ctx context.Context, b *bot.Bot, update *models.Update) {
	msg := update.Message
	if msg == nil || msg.Text == "" {
		return
	}

	err := s.send(ctx, b, &bot.SendMessageParams{ChatID: msg.Chat.ID, Text: msg.Text})
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("sendMessage: %v", err)
	}
}

func (s *sender) send(ctx context.Context, b *bot.Bot, params *bot.SendMessageParams) error {
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		if delay := time.Until(s.next); delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}

		s.next = time.Now().Add(s.interval)
		_, err = b.SendMessage(ctx, params)
		var limit *bot.TooManyRequestsError
		if !errors.As(err, &limit) || limit.RetryAfter <= 0 {
			return err
		}

		// Honor retry_after even if the retry failed: the next message must wait too.
		retryAt := time.Now().Add(time.Duration(limit.RetryAfter) * time.Second)
		if retryAt.After(s.next) {
			s.next = retryAt
		}
	}
	return err
}
