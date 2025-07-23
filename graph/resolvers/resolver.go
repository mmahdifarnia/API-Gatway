package resolvers

import (
	"github.com/visakm/grpc/protobuf/aaa_pb"
	"github.com/visakm/grpc/protobuf/archetype_pb"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	ArchetypeMicroStub archetype_pb.ArchetypeMicroClient
	AAAMicroStub       aaa_pb.AAAMicroClient
}
