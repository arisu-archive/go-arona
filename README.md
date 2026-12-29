<div align="center">

# 🎮 Arona Client

[![Go Reference](https://pkg.go.dev/badge/github.com/arisu-archive/go-arona/v2/arona.svg)](https://pkg.go.dev/github.com/arisu-archive/go-arona/v2/arona) [![Go Report Card](https://goreportcard.com/badge/github.com/arisu-archive/go-arona)](https://goreportcard.com/report/github.com/arisu-archive/go-arona) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT) [![CI](https://github.com/arisu-archive/go-arona/actions/workflows/ci.yml/badge.svg)](https://github.com/arisu-archive/go-arona/actions/workflows/ci.yml) [![Codecov](https://codecov.io/gh/arisu-archive/go-arona/graph/badge.svg)](https://codecov.io/gh/arisu-archive/go-arona)

**A robust Go client library for interacting with Blue Archive game servers**

[Features](#-features) • [Installation](#-installation) • [Quick Start](#-quick-start) • [Documentation](#-documentation) • [Contributing](#-contributing)

</div>

---

## 📖 Overview

Arona Client is a comprehensive Go library that provides a clean, idiomatic interface for communicating with Blue Archive game servers. It handles the complex protocol encoding, encryption, session management, and API interactions, allowing developers to focus on building applications rather than dealing with low-level protocol details.

### Key Highlights

- 🔐 **Secure Communication**: Built-in RSA encryption and AES session key management
- 🌍 **Multi-Region Support**: Supports Asia, Taiwan, North America, Europe, and Korea servers
- 🎯 **Type-Safe API**: Leverages Protocol Buffers and FlatBuffers for type safety
- 🧩 **Modular Design**: Clean service-oriented architecture with dedicated modules for each game feature
- ⚡ **Performance**: Efficient request processing with connection pooling and gzip compression
- 🧪 **Well-Tested**: Comprehensive test coverage using Ginkgo/Gomega

## ✨ Features

### Core Services

- **Account Management** - Authentication, Nexon account validation, session handling
- **Arena** - Competitive ranking information, daily rewards, and cumulative time rewards
- **Cafe** - Cafe info retrieval, character interactions, and character summoning
- **Clan Operations** - Clan search and member lists
- **Eliminate Raid** - Specialized eliminate raid lobby, opponent search, team formations, and rankings
- **Friend System** - Friend search, bulk lookup, and detailed info retrieval
- **Queuing System** - Ticket management and SQLCipher crypto key retrieval
- **Raid System** - Raid lobby access, opponent search, team formations, rankings
- **Shop** - Merchandise purchases

### Advanced Capabilities

- Custom JSON serialization support
- Flexible request builder pattern
- Automatic protocol encoding with checksum validation
- Session-based encryption/decryption
- Multipart form data handling
- Comprehensive error handling with typed error responses

## 📦 Installation

Add the library to your Go module:

```bash
go get github.com/arisu-archive/go-arona/v2/arona
```

Or install the `arona` CLI tool:

```bash
go install github.com/arisu-archive/go-arona/v2/cmd/arona@latest
```

### Upgrading from v1

Change the package import to `github.com/arisu-archive/go-arona/v2/arona` and run `go mod tidy` after updating your imports.

- Review calls to `Shop.BuyMerchandise`. They now send purchase requests and can spend in-game resources.
- Pass EliminateRaid search options on each call that needs them. Reusing the builder keeps its original rank or score. Direct calls to `GetOpponents` still update the payload you pass in.
- Use `errors.Is` or `errors.As` when handling service errors. The messages now include the operation and failure stage.

### Requirements

- Go 1.25 or newer; automatic toolchain selection is defined in `go.mod`
- Dependencies are managed via Go modules

### CLI Usage

The `cmd/arona` CLI retrieves and decrypts SQLCipher keys from the queuing gateway. Pass `--server` (`asia`, `taiwan`, `north-america`, `europe`, or `korea`) and `--key` (defaults to `./keys/key.pem`). The `--key` file must contain an RSA public key in a single PKIX-encoded `PUBLIC KEY` PEM block (`-----BEGIN PUBLIC KEY-----`), with no PEM headers or trailing data; PKCS#1 `RSA PUBLIC KEY` blocks are not accepted:

```bash
# Show help and available flags
arona --server taiwan --help

# Fetch SQLCipher keys as plain text or JSON
arona --server taiwan keys --key ./keys/key.pem
arona --server taiwan keys --key ./keys/key.pem --json
```

## 🚀 Quick Start

Each example below is a self-contained Go program. Replace the placeholder RSA public key, negotiated AES key bundles, session credentials, and account IDs with your own values before running against a server.

### Basic Setup

```go
package main

import (
	"context"
	"crypto/rsa"
	"fmt"
	"log"

	"github.com/arisu-archive/arona-protos/protos"
	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	// Replace with your parsed RSA public key.
	var publicKey *rsa.PublicKey

	client := arona.NewClient(
		publicKey,
		nil, // Use default HTTP client
	).WithServer(arona.ServerAsia)

	ctx := context.Background()

	// Replace with your active session key and negotiated 16-byte AES-128 key/IV bundles.
	session := &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 123456,
			MxToken:         "your-mx-token",
		},
		ClientKeyBundle: arona.AESKeyBundle{
			Key: make([]byte, 16), // Replace with your 16-byte client AES key
			IV:  make([]byte, 16), // Replace with your 16-byte client AES IV
		},
		ServerKeyBundle: arona.AESKeyBundle{
			Key: make([]byte, 16), // Replace with your 16-byte server AES key
			IV:  make([]byte, 16), // Replace with your 16-byte server AES IV
		},
		RequestCount: 0,
	}

	// Example: Authenticate
	authResp, err := client.Account.Authenticate(ctx, session)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Authenticated (server version: %d)\n", authResp.CurrentVersion)
}
```

### Working with Different Servers

```go
package main

import (
	"crypto/rsa"
	"fmt"

	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	var pubKey *rsa.PublicKey // Replace with your parsed RSA public key

	// Create a base client and derive region-specific clients
	client := arona.NewClient(pubKey, nil)
	asiaClient := client.WithServer(arona.ServerAsia)
	naClient := client.WithServer(arona.ServerNorthAmerica)
	euClient := client.WithServer(arona.ServerEurope)

	// Or switch servers dynamically without modifying the original client
	krClient := asiaClient.WithServer(arona.ServerKorea)

	fmt.Println(asiaClient.GameURL, naClient.GameURL, euClient.GameURL, krClient.GameURL)
}
```

### Arena Operations

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/arisu-archive/arona-protos/protos"
	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	ctx := context.Background()
	client := arona.NewClient(nil, nil).WithServer(arona.ServerAsia)
	session := &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 123456,
			MxToken:         "your-mx-token",
		},
	}

	// Get arena rankings
	rankings, err := client.Arena.GetRanks(ctx, session, 1, 100)
	if err != nil {
		log.Fatal(err)
	}

	for _, user := range rankings.TopRankedUserDBs {
		fmt.Printf("Rank %d: %s\n", user.Rank, user.NickName)
	}
}
```

### Raid System

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/arisu-archive/arona-protos/protos"
	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	ctx := context.Background()
	client := arona.NewClient(nil, nil).WithServer(arona.ServerAsia)
	session := &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 123456,
			MxToken:         "your-mx-token",
		},
	}
	const accountID int64 = 123456

	// Search raid opponents by rank
	opponents, err := client.Raid.WithOpponentRank(100).Search(ctx, session)
	if err != nil {
		log.Fatal(err)
	}

	// Or search by score
	opponents, err = client.Raid.WithOpponentScore(5000000).Search(ctx, session)
	if err != nil {
		log.Fatal(err)
	}

	// Get raid lobby info
	lobby, err := client.Raid.Lobby(ctx, session)
	if err != nil {
		log.Fatal(err)
	}

	// Get best team for a player
	team, err := client.Raid.GetBestTeam(ctx, session, accountID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Opponents: %d, Season: %v, Teams: %d\n",
		len(opponents.OpponentUserDBs), lobby.SeasonType, len(team.RaidTeamSettingDBs))
}
```

### Friend System

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
	"github.com/arisu-archive/arona-protos/protos"
	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	ctx := context.Background()
	client := arona.NewClient(nil, nil).WithServer(arona.ServerAsia)
	session := &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 123456,
			MxToken:         "your-mx-token",
		},
	}
	const friendAccountID int64 = 654321

	// Search for friends by friend code and level option
	results, err := client.Friend.Search().
		ByCode("FRIENDCODE").
		WithLevelOption(flatdata.FriendSearchLevelOptionRecommend).
		Execute(ctx, session)
	if err != nil {
		log.Fatal(err)
	}

	// Get detailed friend info
	friendInfo, err := client.Friend.GetDetail(ctx, session, friendAccountID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d friends; detail nickname: %s\n", len(results.SearchResult), friendInfo.Nickname)
}
```

### Custom Request Builder

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/arisu-archive/arona-protos/protos"
	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	ctx := context.Background()
	client := arona.NewClient(nil, nil).WithServer(arona.ServerAsia)
	session := &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 123456,
			MxToken:         "your-mx-token",
		},
	}

	// Build a custom request with headers and execute it via Client.Do
	payload := arona.RaidLobbyRequestWrapper{
		RaidLobbyRequest: &protos.RaidLobbyRequest{},
	}
	req, err := client.R().
		WithSession(session).
		WithHeader("Custom-Header", "value").
		Game(ctx, protos.Protocol_Raid_Lobby, payload)
	if err != nil {
		log.Fatal(err)
	}

	result := new(protos.RaidLobbyResponse)
	resp, err := client.Do(req, result)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Status: %d, Season: %v\n", resp.StatusCode, result.SeasonType)
}
```

## 📚 Documentation

### Available Servers

| Server | Gateway API | Game API |
|--------|------------|----------|
| Asia | `https://nxm-th-bagl.nexon.com:5100/` | `https://nxm-th-bagl.nexon.com:5000/` |
| Taiwan | `https://nxm-tw-bagl.nexon.com:5100/` | `https://nxm-tw-bagl.nexon.com:5000/` |
| North America | `https://nxm-or-bagl.nexon.com:5100/` | `https://nxm-or-bagl.nexon.com:5000/` |
| Europe | `https://nxm-eu-bagl.nexon.com:5100/` | `https://nxm-eu-bagl.nexon.com:5000/` |
| Korea | `https://nxm-kr-bagl.nexon.com:5100/` | `https://nxm-kr-bagl.nexon.com:5000/` |

### Session Management

Sessions are managed through the `UserSession` type which maintains:
- Session keys from the game server
- Client and server AES key bundles for encryption
- Request counter for packet sequencing

```go
package main

import (
	"fmt"

	"github.com/arisu-archive/arona-protos/protos"
	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	// Replace with your 16-byte AES-128 keys and IVs from session negotiation.
	clientKey := make([]byte, 16)
	clientIV := make([]byte, 16)
	serverKey := make([]byte, 16)
	serverIV := make([]byte, 16)

	session := &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 123456,
			MxToken:         "your-mx-token",
		},
		ClientKeyBundle: arona.AESKeyBundle{
			Key: clientKey,
			IV:  clientIV,
		},
		ServerKeyBundle: arona.AESKeyBundle{
			Key: serverKey,
			IV:  serverIV,
		},
		RequestCount: 0,
	}

	fmt.Printf("Session account=%d requestCount=%d\n", session.AccountServerId, session.RequestCount)
}
```

### Error Handling

The library provides typed errors for better error handling:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/arisu-archive/arona-protos/protos"
	"github.com/arisu-archive/go-arona/v2/arona"
)

func main() {
	ctx := context.Background()
	client := arona.NewClient(nil, nil).WithServer(arona.ServerAsia)
	session := &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: 123456,
			MxToken:         "your-mx-token",
		},
	}

	resp, err := client.Account.Authenticate(ctx, session)
	if err != nil {
		var sessionErr *arona.InvalidSessionError
		var apiErr *arona.ErrWebAPIError
		switch {
		case errors.As(err, &sessionErr):
			// Handle invalid session
			log.Fatalf("Session error: %s (code: %d)", sessionErr.Error(), sessionErr.Code())
		case errors.As(err, &apiErr):
			// Handle API error
			log.Fatalf("API error: code=%d, reason=%s", apiErr.Code(), apiErr.Packet.Reason)
		default:
			// Handle transport or other unexpected errors
			log.Fatalf("Request failed: %v", err)
		}
	}

	fmt.Printf("Authenticated (server version: %d)\n", resp.CurrentVersion)
}
```

### Custom JSON Serialization

Implement the `JSONSerializer` interface for custom serialization. Configure `JSONSerializer` (and other client fields) before sharing the client across goroutines:

```go
package main

import (
	"encoding/json"
	"io"

	"github.com/arisu-archive/go-arona/v2/arona"
)

type CustomSerializer struct{}

func (s *CustomSerializer) Serialize(v any, indent string) ([]byte, error) {
	if indent != "" {
		return json.MarshalIndent(v, "", indent)
	}
	return json.Marshal(v)
}

func (s *CustomSerializer) Deserialize(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func (s *CustomSerializer) DeserializeReader(r io.Reader, v any) error {
	return json.NewDecoder(r).Decode(v)
}

func main() {
	client := arona.NewClient(nil, nil).WithServer(arona.ServerAsia)
	// Use custom serializer
	client.JSONSerializer = &CustomSerializer{}
}
```

## 🏗️ Project Structure

```
.
├── arona/
│   ├── account.go           # Account service
│   ├── arena.go             # Arena service
│   ├── cafe.go              # Cafe service
│   ├── clan.go              # Clan service
│   ├── client.go            # Client initialization, configuration, and service registration
│   ├── eliminate_raid.go    # Eliminate raid service
│   ├── errors.go            # Error types
│   ├── friend.go            # Friend service
│   ├── processor.go         # Request/response cryptographic processing
│   ├── queuing.go           # Queuing service
│   ├── raid.go              # Raid service
│   ├── request.go           # Request builder and multipart encoding
│   ├── request_packet.go    # Request packet population and RSA encryption
│   ├── response.go          # Response decoding and API error mapping
│   ├── serializer.go        # JSON serialization interface and default implementation
│   ├── server.go            # Server regions and endpoint resolution
│   ├── service.go           # Shared typed game operation executor
│   ├── shop.go              # Shop service
│   └── transport.go         # HTTP execution, decompression, decryption, and body lifecycle
├── cmd/
│   └── arona/
│       ├── command.go       # CLI flags and keys command
│       ├── crypto.go        # AES key generation and SQLCipher key decryption
│       └── main.go          # CLI entry point
├── go.mod
├── go.sum
├── lefthook.yml
├── LICENSE
├── README.md
└── Taskfile.yml
```

## 🧪 Testing

The project uses Ginkgo and Gomega. Local development and CI share a single [Taskfile.yml](Taskfile.yml) that pins repository tools (`golangci-lint`, `lefthook`, `govulncheck`, `actionlint`, `gitleaks`, `editorconfig-checker`, and `pinact`) and invokes them through `go run ...@version` using the Go toolchain declared in `go.mod`.

Install [Go](https://go.dev/) (1.25 or newer) and [Task](https://taskfile.dev/), then verify active versions and run the same checks enforced by CI:

```bash
# Print active Go, Task, configured Taskfile tool pins, and self-reporting tool versions
task doctor

# Run the full local CI verification suite (build, vet, fmt, lint, mod, hooks, editorconfig, actions, secrets, race tests)
task ci

# Run individual checks
task fmt:check
task lint
task vet
task test:race

# Run tests with the atomic coverage profile and function summary
task test:cover

# Run vulnerability scan (requires network access)
task vulncheck

# Run a specific test package directly
go test -race -v ./arona
```

To use a pre-installed binary instead of `go run` for a tool, override its Task variable:

```bash
task lint GOLANGCI_LINT=golangci-lint
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

### Development Setup

1. Install [Go](https://go.dev/) (1.25 or newer) and [Task](https://taskfile.dev/).

2. Clone the repository:
   ```bash
   git clone https://github.com/arisu-archive/go-arona.git
   cd go-arona
   ```

3. Download dependencies and inspect active Go, Task, and configured tool pins:
   ```bash
   go mod download
   task doctor
   ```

4. Optionally install Git hooks managed by Lefthook (`pre-commit`, `commit-msg`, `pre-push`, `post-merge`, and `post-checkout`):
   ```bash
   task hooks:install
   ```

5. Run verification before opening a PR:
   ```bash
   task fmt
   task ci
   ```

### Guidelines

- Follow Go best practices and idiomatic code style
- Write tests for new features
- Update documentation for API changes
- Run `task ci` (and `task vulncheck` when online) before submitting a PR
- Use conventional commit messages (enforced by `task commit-msg` when hooks are installed)

## 📋 Roadmap

- [ ] Add more comprehensive examples
- [ ] Implement rate limiting and retry logic
- [ ] Add support for WebSocket connections
- [ ] Expand test coverage
- [ ] Add benchmarks
- [ ] Create detailed API documentation site

## ⚠️ Disclaimer

This project is for educational purposes only. Use at your own risk. The authors are not responsible for any misuse or damage caused by this library. Please respect the game's terms of service.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

```
Copyright (c) 2024 Arisu Archive

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction...
```

## 🙏 Acknowledgments

- Blue Archive game by Nexon
- Protocol Buffers and FlatBuffers communities
- All contributors to the Arisu Archive project

## 📞 Support

- 📫 Issues: [GitHub Issues](https://github.com/arisu-archive/go-arona/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/arisu-archive/go-arona/discussions)
- 🌟 Star this repo if you find it helpful!

---

<div align="center">

**Made with ❤️ by the Arisu Archive Team**

[⬆ Back to Top](#-arona-client)

</div>
