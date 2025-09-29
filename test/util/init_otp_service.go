package util

import (
	"github.com/faujiahmat/zentra-auth-service/src/core/broker/producer"
	"github.com/faujiahmat/zentra-auth-service/src/interface/cache"
	"github.com/faujiahmat/zentra-auth-service/src/interface/service"
	"github.com/faujiahmat/zentra-auth-service/src/mock/util"

	serviceimpl "github.com/faujiahmat/zentra-auth-service/src/service"
)

func InitOtpService(rc *producer.RabbitMQ, oc cache.Otp, u *util.UtilMock) service.Otp {
	otpService := serviceimpl.NewOtp(rc, oc, u)
	return otpService
}
