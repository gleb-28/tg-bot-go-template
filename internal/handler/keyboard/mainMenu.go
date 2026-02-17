package keyboard

import "gopkg.in/telebot.v4"

const MainMenuLabel = "Main Menu"

func MainMenuKeyboard() *telebot.ReplyMarkup {
	markup := &telebot.ReplyMarkup{
		ResizeKeyboard: true,
		IsPersistent:   true,
	}

	markup.Reply(
		markup.Row(markup.Text(MainMenuLabel)),
	)

	return markup
}
