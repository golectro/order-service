package handler

import (
	"context"
	"github.com/golectro/order-service/internal/constants"
	proto "github.com/golectro/order-service/internal/delivery/grpc/proto/order"
	"github.com/golectro/order-service/internal/usecase"
	"github.com/golectro/order-service/internal/utils"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderHandler struct {
	proto.UnimplementedOrderServiceServer
	OrderUseCase *usecase.OrderUsecase
}

func (h *OrderHandler) GetOrderByID(ctx context.Context, req *proto.GetOrderByIdRequest) (*proto.GetOrderByIdResponse, error) {
	orderID, err := utils.ParseUUID(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid order ID: %v", err)
	}

	order, err := h.OrderUseCase.GetOrderByID(ctx, orderID)
	if err != nil {
		h.OrderUseCase.Log.Error("Failed to get order by ID: ", err)
		return nil, status.Errorf(codes.NotFound, "%s: %v", constants.OrderNotFound, err)
	}

	if order == nil {
		return nil, status.Errorf(codes.NotFound, "%s", constants.OrderNotFound)
	}

	orderResponse := &proto.GetOrderByIdResponse{
		Id:          order.ID.String(),
		UserId:      order.UserID.String(),
		TotalAmount: int64(order.TotalAmount),
		Status:      string(order.Status),
		CreatedAt:   order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	for _, item := range order.Items {
		orderResponse.Items = append(orderResponse.Items, &proto.OrderItem{
			Id:        item.ID.String(),
			ProductId: item.ProductID.String(),
			Quantity:  int32(item.Quantity),
			Price:     int64(item.Price),
		})
	}

	h.OrderUseCase.Log.Info("Order retrieved successfully for ID: ", req.Id)
	return orderResponse, nil
}
