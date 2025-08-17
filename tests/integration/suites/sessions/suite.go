package sessions

import (
	"github.com/TemaKut/messenger-apigateway/tests/integration/client"
	"github.com/TemaKut/messenger-apigateway/tests/integration/config"
	"github.com/stretchr/testify/suite"
)

type Suite struct {
	suite.Suite
}

func (s *Suite) TestCreateSession() {
	cfg := config.NewTestConfig()

	cl, err := client.NewClient(s.T().Context(), cfg.TestApiGatewayWsAddr)
	if err != nil {
		s.T().Fatalf("error make client. %s", err)
	}

	defer cl.Close()
}
