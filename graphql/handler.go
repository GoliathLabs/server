package graphql

import (
	"net/http"
	"strings"

	gqlserver "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/handler"
	"github.com/traggo/server/generated/gqlschema"
	"github.com/traggo/server/logger"
)

// Limits against requests which repeat a field thousands of times.
const (
	maxBodyBytes = 1 << 20
	maxTokens    = 5000
)

// Handler combines graphql handler and playground handler.
func Handler(endpoint string, resolvers gqlschema.ResolverRoot, directives gqlschema.DirectiveRoot) http.HandlerFunc {
	server := gqlserver.New(gqlschema.NewExecutableSchema(gqlschema.Config{
		Resolvers:  resolvers,
		Directives: directives,
	}))
	server.AddTransport(transport.Options{})
	server.AddTransport(transport.GET{})
	server.AddTransport(transport.POST{})
	server.Use(extension.Introspection{})
	server.AroundResponses(logger.GQLLog())
	server.SetParserTokenLimit(maxTokens)
	playground := handler.Playground("Traggo Playground", endpoint)

	return func(writer http.ResponseWriter, request *http.Request) {
		if acceptHTMLAndNotJSON(request) {
			playground.ServeHTTP(writer, request)
		} else {
			request.Body = http.MaxBytesReader(writer, request.Body, maxBodyBytes)
			server.ServeHTTP(writer, request)
		}
	}
}

func acceptHTMLAndNotJSON(request *http.Request) bool {
	val := request.Header.Get("Accept")
	return strings.Contains(val, "text/html") && !strings.Contains(val, "application/json")
}
