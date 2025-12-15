package usecase

import (
	"scheduler-api/internal/entity"
	"scheduler-api/pkg/events"
)

type GetAllOrderUseCase struct {
	OrderRepository entity.OrderRepositoryInterface
	OrderGetAll    events.EventInterface
	EventDispatcher events.EventDispatcherInterface
}

func NewGetAllOrderUseCase(
	OrderRepository entity.OrderRepositoryInterface,
	OrderGetAll events.EventInterface,
	EventDispatcher events.EventDispatcherInterface,
) *GetAllOrderUseCase {
	return &GetAllOrderUseCase{
		OrderRepository: OrderRepository,
		OrderGetAll:    OrderGetAll,
		EventDispatcher: EventDispatcher,
	}
}

func (c *GetAllOrderUseCase) Execute() ([]entity.Order, error) {
	orders ,err := c.OrderRepository.GetAll()
	if err != nil {
		return nil, err
	}

	c.OrderGetAll.SetPayload(orders)
	c.EventDispatcher.Dispatch(c.OrderGetAll)

	return orders, nil
}
