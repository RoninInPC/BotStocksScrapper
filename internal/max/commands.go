package max

import (
	"errors"

	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

type FilterFunc func(u schemes.UpdateInterface) bool
type Command struct {
	Name        string
	Description string
	Filter      FilterFunc
	Action      HandleFunc
}

type Commands []Command

func MakeCommand(name, description string, filter FilterFunc, action HandleFunc) Command {
	return Command{
		Name:        name,
		Description: description,
		Filter:      filter,
		Action:      action,
	}
}

func GetMessageFromUpdate(update schemes.UpdateInterface) (string, error) {
	u, err := update.(*schemes.MessageCreatedUpdate)
	if !err {
		return "", errors.New(`Update is not a MessageCreatedUpdate`)
	}
	return u.Message.Body.Text, nil
}

func GetUser(update schemes.UpdateInterface) schemes.User {
	switch update.(type) { // Определение типа пришедшего обновления
	case *schemes.BotStartedUpdate:
		u := update.(*schemes.BotStartedUpdate)
		return u.User
	case *schemes.MessageCreatedUpdate:
		u := update.(*schemes.MessageCreatedUpdate)
		return u.Message.Sender
	case *schemes.MessageCallbackUpdate:
		u := update.(*schemes.MessageCallbackUpdate)
		return u.Message.Sender
	}
	return schemes.User{}
}

func GetMessageID(update schemes.UpdateInterface) string {
	switch update.(type) { // Определение типа пришедшего обновления
	case *schemes.MessageCreatedUpdate:
		u := update.(*schemes.MessageCreatedUpdate)
		return u.Message.Body.Mid
	case *schemes.MessageCallbackUpdate:
		u := update.(*schemes.MessageCallbackUpdate)
		return u.Message.Body.Mid
	}
	return "-1"
}
