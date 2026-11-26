package bot

import (
	"BotStocksScrapper/internal/max"
)

type BotService struct {
	MaxBot *max.MaxBot
}

func (botService *BotService) Work() {
	botService.MaxBot.Work()
}
