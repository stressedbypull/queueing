package bufferstream

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSave(t *testing.T) {
	t.Run("Save its working, success", func(t *testing.T) {

		wantedErr := AERROR

		mockService := NewMockServiceInterface()
		mockService.m.On("ElaborateMessage", []Message{1, 2, 3}).Return([]error{AERROR})

		result := mockService.ElaborateMessage([]Message{1, 2, 3})
		resultService := NewService(&Service{})
		actualRes := resultService.ElaborateMessage([]Message{1, 2, 3})
		assert.NotNil(t, result)
		assert.Len(t, result, 1)
		assert.Equal(t, wantedErr, result[0])

		assert.Len(t, result, 1)
		//assert.Equal(t, len(result), len(actualRes))
		assert.Contains(t, result, AERROR)
		assert.Contains(t, actualRes, AERROR)

		mockService.m.AssertExpectations(t)

	})
}
