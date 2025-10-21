package bufferstream

import (
	"errors"
	"fmt"
	"sync"
)

type Message int
type CERR struct {
	Message string
	Code    string
}

type ServiceInterface interface {
	ElaborateMessage(m []Message) []error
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

var (
	AERROR = CERR{Message: "Something wrong happened", Code: "ERR_A"}
	BERROR = CERR{Message: "Another specific error", Code: "ERR_B"}
	CERROR = CERR{Message: "Yet another error", Code: "ERR_C"}
)

func (s *Service) ElaborateMessage(messageArray []Message) []error {
	var wg sync.WaitGroup
	ch := make(chan error, len(messageArray))
	for _, message := range messageArray {
		wg.Add(1)
		go func(m Message) {
			defer wg.Done()
			DoSomething(m, ch)
		}(message)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	//Collect all errors from channel
	var errors []error
	for err := range ch {
		HandleError(err)
		errors = append(errors, err)
	}

	return errors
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
	} else if number == 0 {
		return errors.New("default")
	}
	return nil
}

func HandleError(err error) {
	var cerr CERR
	switch {
	case errors.As(err, &cerr):
		switch cerr.Code {
		case AERROR.Code:
			fmt.Printf("Handling AERROR: %s\n", err)
		case BERROR.Code:
			fmt.Printf("Handling BERROR: %s\n", err)
		case CERROR.Code:
			fmt.Printf("Handling CERROR: %s\n", err)
		default:
			fmt.Printf("Unknown CERR: %s\n", err)
		}
	default:
		fmt.Printf("Different error type: %s\n", err)
	}
}
