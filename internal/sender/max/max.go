package max

import (
	"BotStocksScrapper/internal/entity"
	"BotStocksScrapper/internal/mappers"
	"context"
	"errors"
	"fmt"

	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

type MaxSender struct {
	maxBot *maxbot.Api
	chatID int64
}

func NewMaxSender(maxBot *maxbot.Api, chatID int64) *MaxSender {
	return &MaxSender{maxBot: maxBot, chatID: chatID}
}

func (s *MaxSender) Send(stock entity.StockInfo) error {
	if s.maxBot == nil {
		return errors.New("Клиент телеграма не инициализирован")
	}

	msg := mappers.StockInfoToStringMsg(stock)
	botInfo, _ := s.maxBot.Bots.GetBot(context.Background())
	msg = fmt.Sprintf("%s\n\n%s", msg, "@"+botInfo.Username)
	chatMessage := maxbot.NewMessage().SetChat(s.chatID).SetFormat(schemes.Markdown).SetText(msg)

	return s.maxBot.Messages.Send(context.Background(),chatMessage)
}