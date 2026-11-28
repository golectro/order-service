package client

import (
	"context"
	"fmt"
	pb "github.com/golectro/order-service/internal/delivery/grpc/proto/address"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type UserClient struct {
	client pb.AddressServiceClient
	log    *logrus.Logger
	viper  *viper.Viper
}

func NewUserClient(log *logrus.Logger, viper *viper.Viper) *UserClient {
	conn, err := grpc.Dial(viper.GetString("GRPC_USER_SERVICE"), grpc.WithInsecure())
	if err != nil {
		return nil
	}

	client := pb.NewAddressServiceClient(conn)

	return &UserClient{
		client: client,
		log:    log,
		viper:  viper,
	}
}

func (a *UserClient) GetAddress(token string) (*pb.GetAddressResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	md := metadata.New(map[string]string{
		"authorization": token,
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	resp, err := a.client.GetAddress(ctx, &pb.GetAddressRequest{})
	if err != nil {
		a.log.Error("Failed to get address: ", err)
		return nil, fmt.Errorf("failed to get address: %w", err)
	}

	if resp == nil {
		return nil, fmt.Errorf("no address found")
	}

	return resp, nil
}
