package keyboard

import (
	b "tgbotgotemplate/internal"
	"tgbotgotemplate/internal/middleware/auth"

	"gopkg.in/telebot.v4"
)

func MustInitKeyboardHandler(bot *b.Bot) {
	bot.Handle(MainMenuLabel, createMainMenuHandler(bot), auth.CreateAuthMiddleware(bot))
}

func createMainMenuHandler(bot *b.Bot) telebot.HandlerFunc {
	return func(ctx telebot.Context) error {
		_ = bot
		return nil
	}
}
