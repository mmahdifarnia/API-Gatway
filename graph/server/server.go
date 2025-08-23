package server

import (
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/ast"

	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/generated"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/resolvers"
	grpcClient "gitlab.testiny.ir/mirror-map/backend/grpc/client"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func injectServices() *resolvers.Resolver {

	ArchetypeMicroStub := archetype_pb.NewArchetypeMicroClient(grpcClient.Connect(config.APP_CONFIG.GRPC_ARCHETYPE_SERVER_ADDR))
	AAAMicroStub := aaa_pb.NewAAAMicroClient(grpcClient.Connect(config.APP_CONFIG.GRPC_AAA_SERVER_ADDR))
	return &resolvers.Resolver{
		ArchetypeMicroStub: ArchetypeMicroStub,
		AAAMicroStub:       AAAMicroStub,
	}
}

func Serve() (*handler.Server, http.Handler) {

	srv := handler.New(generated.NewExecutableSchema(generated.Config{
		Resolvers: injectServices(),
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	playground := playground.ApolloSandboxHandler("GraphQL Playground", config.APP_CONFIG.GQL_SERVER_ROUTE)

	return srv, playground
}
