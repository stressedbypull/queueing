package bufferstream

import (
	"errors"
	"fmt"
	"sync"
)

type Message int
type CERR struct {
	Message string
}

type ServiceInterface interface {
	ElaborateMessage(m []Message)
}

type Service struct {
	ServiceInterface
}

func NewService(i ServiceInterface) *Service {
	return &Service{
		ServiceInterface: i,
	}
}

func (e CERR) Error() string {
	return e.Message
}

func (m *Message) ToInt() int {
	return int(*m)
}

var AERROR = CERR{
	Message: "Something wrong happened",
}

func (s *Service) ElaborateMessage(messageArray []Message) error {
	var wg sync.WaitGroup
	ch := make(chan error, len(messageArray))
	for _, message := range messageArray {
		wg.Add(1)
		go func(m Message) {
			DoSomething(m, ch)
		}(message)
	}

	return nil
}

func DoSomething(m Message, chErr chan<- error) {
	err := Save(m.ToInt())
	if err != nil {
		chErr <- err
	}

}

func Save(number int) error {
	if number > 0 {
		return AERROR
	}
	return nil
}

func HandleError(err error) {
	switch {
	case errors.Is(err, AERROR):
		fmt.Printf("Hey there was an error all anm E KTM %w", err)
	default:
		fmt.Printf("Hey all ANM E KTM there was an error NOT SIGNALED HERE %w", err)

	}

}
