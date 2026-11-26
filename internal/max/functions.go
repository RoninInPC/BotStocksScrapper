package max

import (
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

type HandleFunc interface {
	Action(u schemes.UpdateInterface)
}

type SimpleAction func(maxBot *MaxBot, u schemes.UpdateInterface)
type SimpleActionStruct struct {
	SimpleAction SimpleAction
	maxBot       *MaxBot
}

func (s SimpleActionStruct) Action(u schemes.UpdateInterface) {
	s.SimpleAction(s.maxBot, u)
}
