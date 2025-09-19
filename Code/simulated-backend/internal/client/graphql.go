package client

import (
	"fmt"
	"net/http"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/Khan/genqlient/graphql"
)

type authedTransport struct {
	adminSecret string
	wrapped     http.RoundTripper
}

func (t *authedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("x-hasura-admin-secret", t.adminSecret)
	return t.wrapped.RoundTrip(req)
}

func initGraphqlClient(hasuraConfig config.HasuraConfig) graphql.Client {
	httpClient := &http.Client{Transport: &authedTransport{
		adminSecret: hasuraConfig.AdminSecret,
		wrapped:     http.DefaultTransport,
	}}

	graphqlClient := graphql.NewClient(fmt.Sprintf("%s/v1/graphql", hasuraConfig.Endpoint), httpClient)

	return graphqlClient
}
