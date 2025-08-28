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
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/grpc/stub"
)

// var resolver *resolvers.Resolver

// func init() {
// 	stubs := stub.NewApiGatewayStubs()
// 	resolver = &resolvers.Resolver{
// 		ArchetypeMicroStub: stubs.ArchetypeMicroStub,
// 		AAAMicroStub:       stubs.AAAMicroStub,
// 	}
// }

func Serve() (*handler.Server, http.Handler) {
	stubs := stub.NewApiGatewayStubs()

	srv := handler.New(generated.NewExecutableSchema(generated.Config{
		Resolvers: &resolvers.Resolver{
			ArchetypeMicroStub: stubs.ArchetypeMicroStub,
			AAAMicroStub:       stubs.AAAMicroStub,
		},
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
