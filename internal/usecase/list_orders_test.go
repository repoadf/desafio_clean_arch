package usecase

import (
	"testing"

	"github.com/devfullcycle/20-CleanArch/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) Save(order *entity.Order) error {
	args := m.Called(order)
	return args.Error(0)
}

func (m *MockOrderRepository) FindAll() ([]*entity.Order, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Order), args.Error(1)
}

func TestListOrdersUseCase_Execute_Empty(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	mockRepo.On("FindAll").Return([]*entity.Order{}, nil)

	useCase := NewListOrdersUseCase(mockRepo)
	output, err := useCase.Execute()

	assert.Nil(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 0, len(output))
	mockRepo.AssertExpectations(t)
}

func TestListOrdersUseCase_Execute_WithOrders(t *testing.T) {
	mockRepo := new(MockOrderRepository)

	orders := []*entity.Order{
		{ID: "order-1", Price: 100.0, Tax: 10.0, FinalPrice: 110.0},
		{ID: "order-2", Price: 200.0, Tax: 20.0, FinalPrice: 220.0},
	}
	mockRepo.On("FindAll").Return(orders, nil)

	useCase := NewListOrdersUseCase(mockRepo)
	output, err := useCase.Execute()

	assert.Nil(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, 2, len(output))
	assert.Equal(t, "order-1", output[0].ID)
	assert.Equal(t, 100.0, output[0].Price)
	assert.Equal(t, 10.0, output[0].Tax)
	assert.Equal(t, 110.0, output[0].FinalPrice)
	assert.Equal(t, "order-2", output[1].ID)
	mockRepo.AssertExpectations(t)
}
