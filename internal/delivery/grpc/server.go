package grpc

import (
	"fmt"
	"github.com/golectro/order-service/internal/delivery/grpc/handler"
	"github.com/golectro/order-service/internal/delivery/grpc/interceptor"
	proto "github.com/golectro/order-service/internal/delivery/grpc/proto/order"
	"github.com/golectro/order-service/internal/usecase"
	"log"
	"net"

	"github.com/spf13/viper"
	"google.golang.org/grpc"
)

func StartGRPCServer(orderUC *usecase.OrderUsecase, port int, viper *viper.Viper) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryRequestIDInterceptor(),
			interceptor.UnaryLoggingInterceptor(orderUC.Log),
		),
	)

	userHandler := &handler.OrderHandler{OrderUseCase: orderUC}
	proto.RegisterOrderServiceServer(grpcServer, userHandler)

	log.Printf("gRPC server listening at :%d\n", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
