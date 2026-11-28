package client

import (
	"context"
	"fmt"
	"time"

	pb "github.com/golectro/order-service/internal/delivery/grpc/proto/product"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
)

type ProductClient struct {
	client pb.ProductServiceClient
	log    *logrus.Logger
	viper  *viper.Viper
}

func NewProductClient(log *logrus.Logger, viper *viper.Viper) *ProductClient {
	conn, err := grpc.Dial(viper.GetString("GRPC_PRODUCT_SERVICE"), grpc.WithInsecure())
	if err != nil {
		return nil
	}

	client := pb.NewProductServiceClient(conn)

	return &ProductClient{
		client: client,
		log:    log,
		viper:  viper,
	}
}

func (p *ProductClient) GetProductByID(ctx context.Context, productID string) (*pb.GetProductByIdResponse, error) {
	req := &pb.GetProductByIdRequest{
		Id: productID,
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := p.client.GetProductById(ctx, req)
	if err != nil {
		p.log.WithError(err).Error("Failed to get product by ID")
		return nil, fmt.Errorf("failed to get product by ID: %w", err)
	}
	if resp == nil {
		p.log.Warn("Product not found for ID: ", productID)
		return nil, fmt.Errorf("product not found for ID: %s", productID)
	}
	return resp, nil
}

func (p *ProductClient) DecreaseQuantityByIds(ctx context.Context, items []*pb.DecreaseQuantityItem) error {
	req := &pb.DecreaseQuantityByIdsRequest{
		Items: items,
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := p.client.DecreaseQuantityByIds(ctx, req)
	if err != nil {
		p.log.WithError(err).Error("Failed to decrease product quantities by IDs")
		return fmt.Errorf("failed to decrease product quantities by IDs: %w", err)
	}
	return nil
}
