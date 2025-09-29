package grpc

import (
	"github.com/faujiahmat/zentra-auth-service/src/core/grpc/client"
	"github.com/faujiahmat/zentra-auth-service/src/core/grpc/delivery"
	"github.com/faujiahmat/zentra-auth-service/src/core/grpc/handler"
	"github.com/faujiahmat/zentra-auth-service/src/core/grpc/interceptor"
	"github.com/faujiahmat/zentra-auth-service/src/core/grpc/server"
	"github.com/faujiahmat/zentra-auth-service/src/infrastructure/config"
	"github.com/faujiahmat/zentra-auth-service/src/interface/service"
)

func InitServer(os service.Otp) *server.Grpc {
	otpHandler := handler.NewOtpGrpc(os)
	unaryResponseInterceptor := interceptor.NewUnaryResponse()

	grpcServer := server.NewGrpc(config.Conf.CurrentApp.GrpcPort, otpHandler, unaryResponseInterceptor)
	return grpcServer
}

func InitClient() *client.Grpc {
	unaryRequestInterceptor := interceptor.NewUnaryRequest()
	userDelivery, userConn := delivery.NewUserGrpc(unaryRequestInterceptor)

	grpcClient := client.NewGrpc(userDelivery, userConn)
	return grpcClient
}
