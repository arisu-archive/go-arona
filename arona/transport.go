package arona

import (
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) Do(req *Request, packet any) (*Response, error) {
	resp, payload, err := c.bareDo(req)
	if err != nil {
		return nil, err
	}
	if err := c.decodeResponse(payload, packet); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Client) bareDo(req *Request) (*Response, []byte, error) {
	resp, err := c.client.Do(req.Request)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	rawBody := resp.Body
	defer rawBody.Close()
	resp.Body = http.NoBody

	var reader io.Reader = rawBody
	// Determine if gzip uncompression is needed.
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, gzErr := gzip.NewReader(rawBody)
		if gzErr != nil {
			return nil, nil, fmt.Errorf("failed to create gzip reader: %w", gzErr)
		}
		defer gzReader.Close()
		reader = gzReader
	}

	// Determine if response should be decrypted based on session keys.
	// If we have server keys, we expect encrypted content that needs decryption.
	if hasServerKeyBundle(req.SessionKey) {
		decryptedData, decryptErr := readEncryptedResponse(reader, req.SessionKey)
		if decryptErr != nil {
			return nil, nil, decryptErr
		}
		req.SessionKey.RequestCount++
		return &Response{Response: resp}, decryptedData, nil
	}

	if req.SessionKey != nil {
		req.SessionKey.RequestCount++
	}
	// If no server keys, treat response as plain JSON (no decryption needed).
	response, err := io.ReadAll(reader)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response body: %w", err)
	}
	return &Response{Response: resp}, response, nil
}

func hasServerKeyBundle(session *UserSession) bool {
	return session != nil && len(session.ServerKeyBundle.Key) > 0 && len(session.ServerKeyBundle.IV) > 0
}

func readEncryptedResponse(reader io.Reader, session *UserSession) ([]byte, error) {
	ciphertext, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("response read failed: %w", err)
	}

	// Decode the response payload from base64 string and decrypt it.
	decodedCiphertext, err := base64.StdEncoding.DecodeString(string(ciphertext))
	if err != nil {
		return nil, fmt.Errorf("response base64 decode failed: %w", err)
	}
	decryptedData, err := decryptPayload(decodedCiphertext, session.ClientKeyBundle.Key, session.ClientKeyBundle.IV)
	if err != nil {
		return nil, fmt.Errorf("response decryption failed: %w", err)
	}
	return decryptedData, nil
}
