package handler

import (
	"context"
	"errors"
	"testing"

	"github.com/buysell-technologies/summer-internship-2024-backend/api/domain/model"
	"github.com/buysell-technologies/summer-internship-2024-backend/api/usecase/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// モックの作成
type MockRepository struct {
	mock.Mock
}
// モックの内容
func (m *MockRepository) GetStocks(ctx context.Context, storeID string, limit, offset int) ([]*model.Stock, error) {
	args := m.Called(ctx, storeID, limit, offset)
	return args.Get(0).([]*model.Stock), args.Error(1)
}

func TestGetStocks(t *testing.T) {
	// Arrange
	mockRepo := new(MockRepository)
	u := &usecase{
		Repository: mockRepo,
	}

	ctx := context.Background()
	input := request.GetStocksRequest{
		StoreID: "store123",
		Limit:   nil,
		Offset:  nil,
	}

	expectedStocks := []*model.Stock{
		{
			ID:       "stock1",
			Name:     "Stock 1",
			Quantity: 10,
			Price:    100,
			StoreID:  "store123",
		},
	}

	mockRepo.On("GetStocks", ctx, "store123", 50000, 0).Return(expectedStocks, nil)

	// Act
	stocks, err := u.GetStocks(ctx, input)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedStocks, stocks)

	mockRepo.AssertExpectations(t)
}


// go mod tidy 適切なライブラリを選んで
// 不要なパッケージを最適化する