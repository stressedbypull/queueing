package bufferstream

import (
	"github.com/stretchr/testify/mock"
)

type MockServiceInterface struct {
	m mock.Mock
}

func NewMockServiceInterface() *MockServiceInterface {
	return &MockServiceInterface{}
}

func (mock *MockServiceInterface) ElaborateMessage(messages []Message) []error {
	args := mock.m.Called(messages)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).([]error)
}
