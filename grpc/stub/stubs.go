package stub

import (
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/config"
	grpcClient "gitlab.testiny.ir/mirror-map/backend/grpc/client"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

type ApiGatewayStubs struct {
	ArchetypeMicroStub archetype_pb.ArchetypeMicroClient
	AAAMicroStub       aaa_pb.AAAMicroClient
}

func NewApiGatewayStubs() *ApiGatewayStubs {
	ArchetypeMicroStub := archetype_pb.NewArchetypeMicroClient(grpcClient.Connect(
		config.APP_CONFIG.GRPC_ARCHETYPE_SERVER_ADDR,
		config.APP_CONFIG.GRPC_TLS,
		config.APP_CONFIG.GRPC_CA_FILE,
		func() string {
			if config.APP_CONFIG.APP_ENV == "production" {
				return ""
			} else {
				return "x.test.example.com"
			}
		}(),
	))

	AAAMicroStub := aaa_pb.NewAAAMicroClient(grpcClient.Connect(
		config.APP_CONFIG.GRPC_AAA_SERVER_ADDR,
		config.APP_CONFIG.GRPC_TLS,
		config.APP_CONFIG.GRPC_CA_FILE,
		func() string {
			if config.APP_CONFIG.APP_ENV == "production" {
				return ""
			} else {
				return "x.test.example.com"
			}
		}(),
	))
	return &ApiGatewayStubs{
		ArchetypeMicroStub: ArchetypeMicroStub,
		AAAMicroStub:       AAAMicroStub,
	}
}
