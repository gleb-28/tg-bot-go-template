package main

import (
	botpkg "tgbotgotemplate/internal"
	"tgbotgotemplate/internal/core/config"
	l "tgbotgotemplate/internal/core/logger"
	"tgbotgotemplate/internal/db"
	"tgbotgotemplate/internal/feat/user"
	fsmManager "tgbotgotemplate/internal/fsm"
	"tgbotgotemplate/internal/handler/commands"
	"tgbotgotemplate/internal/handler/keyboard"
	"tgbotgotemplate/internal/handler/message"
	"tgbotgotemplate/internal/repo"
	"tgbotgotemplate/internal/session"
	"tgbotgotemplate/internal/text"
)

func main() {
	cfg := config.MustConfig()
	logger := l.MustLogger(cfg.IsDebug, l.MustLoggerBot(cfg.LoggerBotToken), cfg.AdminID)

	database := db.MustDB(cfg, logger)
	userRepo := repo.NewUserRepo(database)
	sessionStore := session.NewStore(logger)
	fsm := fsmManager.New(logger)
	replies := text.NewReplies()
	userService := user.NewUserService(userRepo, sessionStore, logger)

	bot := botpkg.MustBot(cfg, fsm, userService, replies, logger)

	commands.MustInitCommandsHandler(bot)
	commands.MustInitAdminCommandsHandler(bot)
	keyboard.MustInitKeyboardHandler(bot)
	message.MustInitMessagesHandler(bot)

	logger.Info("Bot template started")
	bot.Start()
}
