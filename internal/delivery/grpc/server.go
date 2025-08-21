package grpc

import (
	"fmt"
	"golectro-order/internal/delivery/grpc/handler"
	"golectro-order/internal/delivery/grpc/interceptor"
	proto "golectro-order/internal/delivery/grpc/proto/order"
	"golectro-order/internal/usecase"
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
