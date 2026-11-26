package max

import (
	"BotStocksScrapper/internal/list"
	"BotStocksScrapper/internal/mappers"
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

type MaxBot struct {
	Commands Commands
	BotApi   *maxbot.Api
	adminId  int64
}

func InitMaxBot(token string, adminId int64) (*MaxBot, error) {
	httpCli := &http.Client{
		Timeout: time.Second * 35,
	}

	opts := []maxbot.Option{
		maxbot.WithBaseURL("https://platform-api2.max.ru"),
		maxbot.WithDebugMode(),
		maxbot.WithHTTPClient(httpCli),
	}
	maxBot, err := maxbot.New(token, opts...)
	if err != nil {
		return nil, err
	}
	return &MaxBot{Commands: make(Commands, 0), BotApi: maxBot, adminId: adminId}, nil
}

func (bot *MaxBot) AddCommand(command Command) {
	bot.Commands = append(bot.Commands, command)
}

func (bot *MaxBot) InitBotMenu() {
	sliceArr := make([]schemes.BotCommand, 0)
	for _, action := range bot.Commands {
		if len(action.Description) > 0 {
			sliceArr = append(sliceArr, schemes.BotCommand{
				Name:        action.Name,
				Description: action.Description,
			})
		}
	}
	_, _ = bot.BotApi.Bots.PatchBot(context.Background(), &schemes.BotPatch{Commands: sliceArr})
}

func (bot *MaxBot) DispatchUpdates() {
	for update := range bot.BotApi.GetUpdates(context.Background()) {
		for _, action := range bot.Commands {
			if action.Filter(update) {
				action.Action.Action(update)
			}
		}
	}
}

func (bot *MaxBot) Work() {
	bot.AddCommand(
		MakeCommand(
			"start",
			"Начнём?",
			func(u schemes.UpdateInterface) bool {
				text, err := GetMessageFromUpdate(u)
				if err != nil {
					return false
				}
				return text == "/start"
			},
			SimpleActionStruct{
				maxBot: bot,
				SimpleAction: func(maxBot *MaxBot, u schemes.UpdateInterface) {
					_ = maxBot.BotApi.Messages.Send(context.Background(),
						maxbot.NewMessage().SetChat(u.GetChatID()).SetText("Здравствуйте, я бот, собирающий данные об аномальных объёмах. Подробнее об объёмах в /help."))
				},
			}),
	)
	bot.AddCommand(
		MakeCommand(
			"help",
			"Справка.",
			func(u schemes.UpdateInterface) bool {
				text, err := GetMessageFromUpdate(u)
				if err != nil {
					return false
				}
				return text == "/help"
			},
			SimpleActionStruct{
				maxBot: bot,
				SimpleAction: func(maxBot *MaxBot, u schemes.UpdateInterface) {
					_ = maxBot.BotApi.Messages.Send(context.Background(),
						maxbot.NewMessage().SetChat(u.GetChatID()).SetFormat(schemes.Markdown).SetText(mappers.ToTelegramFormat(list.GetStocksInfoList())))
				},
			}),
	)
	bot.AddCommand(
		MakeCommand(
			"set",
			"Инициализация акции",
			func(u schemes.UpdateInterface) bool {
				text, err := GetMessageFromUpdate(u)
				if err != nil {
					return false
				}
				return text == "/set"
			},
			SimpleActionStruct{
				maxBot: bot,
				SimpleAction: func(maxBot *MaxBot, u schemes.UpdateInterface) {
					if u.GetUserID() != bot.adminId {
						_ = maxBot.BotApi.Messages.Send(context.Background(),
							maxbot.NewMessage().SetChat(u.GetChatID()).SetFormat(schemes.Markdown).SetText("У вас нет доступа к этой функции бота"))
						return
					}
					text, _ := GetMessageFromUpdate(u)
					splitted := strings.Split(text, " ")
					if len(splitted) < 4 {
						_ = maxBot.BotApi.Messages.Send(context.Background(),
							maxbot.NewMessage().SetChat(u.GetChatID()).SetFormat(schemes.Markdown).SetText("Некорректная команда"))
						return
					}
					stockName := splitted[1]
					stockVolume, err := strconv.ParseFloat(splitted[2], 64)
					if err != nil {
						stockVolume = 100 * 1000000
					}
					stockSoloVolume, err := strconv.ParseFloat(splitted[3], 64)
					if err != nil {
						stockSoloVolume = 50 * 1000000
					}
					list.Set(&list.StockScrapeInfo{StockTag: stockName, AnomalySizeVolume: stockVolume, AnomalySizeSolo: stockSoloVolume})
					list.SaveInFile()
				},
			}),
	)
	bot.AddCommand(
		MakeCommand(
			"remove",
			"Удалить акцию",
			func(u schemes.UpdateInterface) bool {
				text, err := GetMessageFromUpdate(u)
				if err != nil {
					return false
				}
				return text == "/remove"
			},
			SimpleActionStruct{
				maxBot: bot,
				SimpleAction: func(maxBot *MaxBot, u schemes.UpdateInterface) {
					if u.GetUserID() != bot.adminId {
						_ = maxBot.BotApi.Messages.Send(context.Background(),
							maxbot.NewMessage().SetChat(u.GetChatID()).SetFormat(schemes.Markdown).SetText("У вас нет доступа к этой функции бота"))
						return
					}
					text, _ := GetMessageFromUpdate(u)
					splitted := strings.Split(text, " ")
					if len(splitted) < 2 {
						_ = maxBot.BotApi.Messages.Send(context.Background(),
							maxbot.NewMessage().SetChat(u.GetChatID()).SetFormat(schemes.Markdown).SetText("Некорректная команда"))
						return
					}
					stockName := splitted[1]
					list.Remove(&list.StockScrapeInfo{StockTag: stockName})
					list.SaveInFile()
				},
			}),
	)
}
