package arona

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/arisu-archive/arona-protos/protos"
)

// Response represents an API response.
type Response struct {
	*http.Response
}

type ResponseData struct {
	Protocol string `json:",omitempty,omitzero"`
	Packet   string `json:",omitempty,omitzero"`
}

func (c *Client) decodeResponse(payload []byte, packet any) error {
	var responseData ResponseData
	decErr := c.JSONSerializer.Deserialize(payload, &responseData)
	if errors.Is(decErr, io.EOF) {
		decErr = nil // ignore EOF errors caused by empty response body
	}
	if decErr != nil {
		return fmt.Errorf("failed to deserialize response data: %w", decErr)
	}

	// Handle error protocol.
	if responseData.Protocol == "Error" {
		errPacket, err := c.handleErrorPacket(responseData)
		if err != nil {
			return err
		}
		return c.handleKnownErrorPacket(errPacket)
	}
	return c.handleResponsePacket(responseData, packet)
}

func (c *Client) handleResponsePacket(responseData ResponseData, packet any) error {
	if err := c.JSONSerializer.Deserialize([]byte(responseData.Packet), packet); err != nil {
		return fmt.Errorf("failed to deserialize response packet: %w", err)
	}
	return nil
}

func (*Client) handleKnownErrorPacket(errPacket *protos.ErrorPacket) error {
	err := NewWebAPIError(errPacket)
	switch err.Code() {
	case protos.WebAPIErrorCode_InvalidSession, protos.WebAPIErrorCode_SessionNotFound,
		protos.WebAPIErrorCode_SessionParseFail, protos.WebAPIErrorCode_SessionInvalidInput,
		protos.WebAPIErrorCode_SessionNotAuth, protos.WebAPIErrorCode_SessionDuplicateLogin,
		protos.WebAPIErrorCode_SessionTimeOver, protos.WebAPIErrorCode_SessionInvalidVersion,
		protos.WebAPIErrorCode_SessionChangeDate, protos.WebAPIErrorCode_NexonNgsmValidateFail:
		return NewInvalidSessionError("invalid session", err)
	}
	return err
}

func (c *Client) handleErrorPacket(responseData ResponseData) (*protos.ErrorPacket, error) {
	errorPacket := new(protos.ErrorPacket)
	if err := c.handleResponsePacket(responseData, errorPacket); err != nil {
		return nil, fmt.Errorf("failed to handle error packet: %w", err)
	}
	return errorPacket, nil
}
