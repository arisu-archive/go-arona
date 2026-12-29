package arona

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"

	"github.com/arisu-archive/arona-protos/protos"

	encoder "github.com/arisu-archive/protocol-encoder-go/v2/pkg/encoder/arona"
)

// apiType represents the type of API being accessed.
type apiType int

// requestParams groups arguments for request construction so we don't exceed argument limits.
type requestParams struct {
	apiType       apiType
	protocol      protos.Protocol
	body          RequestPacketReader
	session       *UserSession
	headers       map[string]string
	gatewayBypass bool
}

// Request represents an API request.
type Request struct {
	*http.Request
	apiType    apiType
	SessionKey *UserSession
}

type RequestBuilder struct {
	client        *Client
	session       *UserSession
	headers       map[string]string
	gatewayBypass bool
}

type multipartWriter struct{}

const (
	gateway apiType = iota
	game
)

func (c *Client) R() *RequestBuilder {
	return &RequestBuilder{
		client:  c,
		headers: make(map[string]string),
	}
}

func (rb *RequestBuilder) WithSession(session *UserSession) *RequestBuilder {
	rb.session = session
	return rb
}

// WithHeader adds a custom header to the request.
func (rb *RequestBuilder) WithHeader(key, value string) *RequestBuilder {
	rb.headers[key] = value
	return rb
}

// WithHeaders adds multiple custom headers to the request.
func (rb *RequestBuilder) WithHeaders(headers map[string]string) *RequestBuilder {
	maps.Copy(rb.headers, headers)
	return rb
}

func (rb *RequestBuilder) WithGatewayBypass() *RequestBuilder {
	rb.gatewayBypass = true
	return rb
}

func (rb *RequestBuilder) Gateway(
	ctx context.Context,
	protocol protos.Protocol,
	body RequestPacketReader,
	opts ...PacketPopulatorOption,
) (*Request, error) {
	return rb.build(ctx, requestParams{
		apiType:       gateway,
		protocol:      protocol,
		body:          body,
		session:       rb.session,
		headers:       rb.headers,
		gatewayBypass: rb.gatewayBypass,
	}, opts...)
}

func (rb *RequestBuilder) Game(
	ctx context.Context,
	protocol protos.Protocol,
	body RequestPacketReader,
	opts ...PacketPopulatorOption,
) (*Request, error) {
	return rb.build(ctx, requestParams{
		apiType:       game,
		protocol:      protocol,
		body:          body,
		session:       rb.session,
		headers:       rb.headers,
		gatewayBypass: rb.gatewayBypass,
	}, opts...)
}

// build creates a new API request from the current client settings and builder state.
func (rb *RequestBuilder) build(
	ctx context.Context,
	params requestParams,
	opts ...PacketPopulatorOption,
) (*Request, error) {
	// Populate packet data without aliasing the caller's option slice.
	populatorOpts := make([]PacketPopulatorOption, 0, len(opts)+1)
	populatorOpts = append(populatorOpts, opts...)
	populatorOpts = append(populatorOpts, withSessionKey(params.session))
	rb.client.populate(params.body.Packet(), params.protocol, populatorOpts...)

	processor := rb.client.newProcessor()
	// Process payload through crypto pipeline.
	payload, err := processor.Process(params.body, params.session, params.gatewayBypass)
	if err != nil {
		return nil, err
	}
	// Encode protocol with checksum.
	checksum := computeHash(payload, 0)
	encodedProtocol := encoder.Encode(params.protocol, checksum)
	// Build final packet.
	packetData := processor.BuildPacket(payload, checksum, encodedProtocol, params.session)
	// Create multipart form.
	mw := &multipartWriter{}
	buf, contentType, err := mw.write(packetData)
	if err != nil {
		return nil, fmt.Errorf("multipart creation failed: %w", err)
	}

	// Build HTTP request.
	req, err := rb.buildHTTPRequest(ctx, params, buf, contentType)
	if err != nil {
		return nil, err
	}

	return &Request{
		Request:    req,
		apiType:    params.apiType,
		SessionKey: params.session,
	}, nil
}

// buildHTTPRequest creates the HTTP request with proper headers.
func (rb *RequestBuilder) buildHTTPRequest(
	ctx context.Context,
	params requestParams,
	body *bytes.Buffer,
	contentType string,
) (*http.Request, error) {
	u, err := rb.client.getBaseURL(params.apiType).Parse("/api/gateway")
	if err != nil {
		return nil, fmt.Errorf("URL parse failed: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), body)
	if err != nil {
		return nil, fmt.Errorf("request creation failed: %w", err)
	}

	req.Header.Set("User-Agent", rb.client.UserAgent)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("mx", "2") //nolint:canonicalheader // required by API
	if rb.client.publicKey != nil {
		req.Header.Set("ks", strconv.FormatInt(int64(rb.client.publicKey.N.BitLen()), 10)) //nolint:canonicalheader // required by API
	}
	req.Header.Set("Accept-Encoding", "identity")
	// Apply custom headers.
	for key, value := range params.headers {
		req.Header.Set(key, value)
	}

	return req, nil
}

func (c *Client) getBaseURL(apiType apiType) *url.URL {
	if apiType == gateway {
		return c.GatewayURL
	}
	return c.GameURL
}

func (*multipartWriter) write(packetData []byte) (*bytes.Buffer, string, error) {
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	writer.SetBoundary(fmt.Sprintf("BestHTTP_HTTPMultiPartForm_%s", randomBoundary())) //nolint:errcheck // cannot fail

	part, err := writer.CreateFormFile("mx", "mx.dat")
	if err != nil {
		return nil, "", fmt.Errorf("form file creation failed: %w", err)
	}
	if _, err := part.Write(packetData); err != nil {
		return nil, "", fmt.Errorf("form file write failed: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("multipart writer close failed: %w", err)
	}
	return buf, writer.FormDataContentType(), nil
}

// randomBoundary generates a random boundary string for multipart form data.
func randomBoundary() string {
	var buf [4]byte
	_, err := io.ReadFull(rand.Reader, buf[:])
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%X", buf[:])
}
