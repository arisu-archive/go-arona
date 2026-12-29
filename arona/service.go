package arona

import (
	"context"
	"fmt"

	"github.com/arisu-archive/arona-protos/protos"
)

type gameOperation[Q RequestPacketReader, R any] protos.Protocol

func (op gameOperation[Q, R]) execute(
	ctx context.Context,
	client *Client,
	session *UserSession,
	param Q,
) (*R, error) {
	protocol := protos.Protocol(op)
	req, err := client.R().WithSession(session).Game(ctx, protocol, param)
	if err != nil {
		return nil, fmt.Errorf("failed to create %s request: %w", protocol, err)
	}
	result := new(R)
	if _, err = client.Do(req, result); err != nil {
		return nil, fmt.Errorf("%s request failed: %w", protocol, err)
	}
	return result, nil
}
