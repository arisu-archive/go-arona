package arona

import (
	"crypto/rsa"
	"net/http"
	"net/url"
	"sync"

	"github.com/arisu-archive/arona-protos/protos"
)

const (
	Version          = "1.82.378581"
	defaultUserAgent = "BestHTTP/2 v2.4.0"
	defaultXorKey    = 0xD9
)

type Client struct {
	clientMu sync.Mutex
	client   *http.Client

	// XorEncryptionKey is the byte used to XOR the payload before sending.
	XorEncryptionKey byte

	// JSONSerializer is used to serialize and deserialize JSON payloads.
	JSONSerializer JSONSerializer

	// User agent used when communicating with the game API.
	UserAgent string

	// PublicKey is the RSA public key used for encrypting sensitive data.
	publicKey *rsa.PublicKey

	server     Server   // The server to which requests will be sent.
	GatewayURL *url.URL // Base URL for gateway requests. Defaults based on the provided server variable.
	GameURL    *url.URL // Base URL for game requests. Defaults based on the provided server variable.

	common service // Reuse a single struct instead of allocating one for each service on the heap.
	// Services used for talking to different parts of the game API.
	Account       *AccountService
	Arena         *ArenaService
	Cafe          *CafeService
	Clan          *ClanService
	EliminateRaid *EliminateRaidService
	Friend        *FriendService
	Queuing       *QueuingService
	Raid          *RaidService
	Shop          *ShopService
}

// service represents a service for interacting with a specific part of the game API.
type service struct {
	client *Client
}

// UserSession holds keys and IVs used for encrypting and forging packets.
type UserSession struct {
	*protos.SessionKey // Session key information
	ClientKeyBundle    AESKeyBundle
	ServerKeyBundle    AESKeyBundle
	RequestCount       int64
}

// NewClient returns a new Arona API client. If a nil httpClient is
// provided, a new http.Client will be used.
func NewClient(publicKey *rsa.PublicKey, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	httpClient2 := *httpClient
	c := &Client{
		client:    &httpClient2,
		publicKey: publicKey,
	}
	return c.initialize()
}

func (c *Client) WithServer(server Server) *Client {
	// Copy a new Client to avoid modifying the original.
	c2 := c.copy()
	c2.server = server
	c2.initialize()
	return c2
}

// initialize sets up the client with default values.
func (c *Client) initialize() *Client {
	// Set default URLs based on the server.
	if c.server != ServerUnknown {
		if c.GatewayURL == nil {
			c.GatewayURL, _ = resolveGatewayURL(c.server)
		}
		if c.GameURL == nil {
			c.GameURL, _ = resolveGameURL(c.server)
		}
	}
	if c.UserAgent == "" {
		c.UserAgent = defaultUserAgent
	}
	if c.XorEncryptionKey == 0 {
		c.XorEncryptionKey = defaultXorKey
	}
	if c.JSONSerializer == nil {
		c.JSONSerializer = &DefaultJSONSerializer{}
	}
	c.common.client = c
	c.Account = (*AccountService)(&c.common)
	c.Arena = (*ArenaService)(&c.common)
	c.Cafe = (*CafeService)(&c.common)
	c.Clan = (*ClanService)(&c.common)
	c.EliminateRaid = (*EliminateRaidService)(&c.common)
	c.Friend = (*FriendService)(&c.common)
	c.Queuing = (*QueuingService)(&c.common)
	c.Raid = (*RaidService)(&c.common)
	c.Shop = (*ShopService)(&c.common)
	return c
}

func (c *Client) copy() *Client {
	c.clientMu.Lock()
	// Copy the underlying http.Client value so we preserve configuration
	// (timeouts, transport, redirect policy, etc.) while still avoiding
	// accidental mutation of the original pointer.
	//
	// Note: this is still a shallow copy of http.Client fields. In particular,
	// Transport (if set) is an interface value and will be shared, which is OK
	// and typical for transports.
	httpClientCopy := *c.client
	clone := &Client{
		client:           &httpClientCopy,
		server:           c.server,
		publicKey:        c.publicKey,
		UserAgent:        c.UserAgent,
		XorEncryptionKey: c.XorEncryptionKey,
		JSONSerializer:   c.JSONSerializer,
	}
	c.clientMu.Unlock()
	// Shallow copy is sufficient since fields are either value types or pointers.
	return clone
}

func (c *Client) newProcessor() Processor {
	return Processor{
		PublicKey:      c.publicKey,
		XorKey:         c.XorEncryptionKey,
		JSONSerializer: c.JSONSerializer,
	}
}
