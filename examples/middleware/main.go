package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"

	"github.com/ad3n/telegram-bot"
	"github.com/ad3n/telegram-bot/models"
)

type callbackFlightKey struct {
	chatID    int64
	messageID int
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithMiddlewares(showMessageWithUserID, showMessageWithUserName),
		bot.WithDefaultHandler(handler),
	}

	b, err := bot.New(os.Getenv("EXAMPLE_TELEGRAM_BOT_TOKEN"), opts...)
	if err != nil {

		panic(err)
	}

	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, "", bot.MatchTypePrefix, func(ctx context.Context, b *bot.Bot, update *models.Update) {
		log.Printf("callback query data: %s", update.CallbackQuery.Data)
	}, singleFlight)

	b.Start(ctx)
}

func showMessageWithUserID(next bot.HandlerFunc) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message != nil {
			log.Printf("%d say: %s", update.Message.From.ID, update.Message.Text)
		}

		next(ctx, b, update)
	}
}

func showMessageWithUserName(next bot.HandlerFunc) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message != nil {
			log.Printf("%s say: %s", update.Message.From.FirstName, update.Message.Text)
		}

		next(ctx, b, update)
	}
}

func singleFlight(next bot.HandlerFunc) bot.HandlerFunc {
	sf := sync.Map{}
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		q := update.CallbackQuery
		var key any
		switch {
		case q.InlineMessageID != "":
			key = q.InlineMessageID
		case q.Message.Message != nil:
			key = callbackFlightKey{chatID: q.Message.Message.Chat.ID, messageID: q.Message.Message.ID}
		default:
			next(ctx, b, update)
			return
		}

		if _, loaded := sf.LoadOrStore(key, struct{}{}); loaded {
			return
		}
		defer sf.Delete(key)

		next(ctx, b, update)
	}
}

func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   update.Message.Text,
	}); err != nil {
		log.Printf("SendMessage: %v", err)
	}
}
