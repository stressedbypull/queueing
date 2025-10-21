package bufferstream

import "github.com/stretchr/testify/mock"

type MockServiceInterface struct {
	m mock.Mock
}

func NewMockServiceInterface() *MockServiceInterface {
	return &MockServiceInterface{}
}
