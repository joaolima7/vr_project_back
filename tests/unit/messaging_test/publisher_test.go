package messaging_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockPublisher struct {
	mock.Mock
}

func (m *MockPublisher) PublishToEntryQueue(messageID, content string) error {
	args := m.Called(messageID, content)
	return args.Error(0)
}

func TestPublishToEntryQueue_Success(t *testing.T) {
	mockPub := new(MockPublisher)
	mockPub.On("PublishToEntryQueue", "123", "test message").Return(nil)

	err := mockPub.PublishToEntryQueue("123", "test message")

	assert.NoError(t, err)
	mockPub.AssertExpectations(t)
}

func TestPublishToEntryQueue_Error(t *testing.T) {
	mockPub := new(MockPublisher)
	expectedErr := assert.AnError
	mockPub.On("PublishToEntryQueue", "123", "test message").Return(expectedErr)

	err := mockPub.PublishToEntryQueue("123", "test message")

	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	mockPub.AssertExpectations(t)
}
