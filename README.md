# SSH Resume

An interactive resume/portfolio accessible via SSH, built with Go and [Charm](https://charm.sh/) libraries. Present your professional information in a beautiful terminal UI with a file-tree navigation system that users can access by simply SSH-ing to your server.

## Features

- 📂 **File-Tree Navigation** - Organize your content in a familiar directory structure with support for nested folders.
- 📄 **Split-View Interface** - Clean split-pane layout with a sidebar for navigation and a main viewport for content.
- 🎨 **Markdown Support** - Write content in markdown with syntax highlighting via [Glamour](https://github.com/charmbracelet/glamour).
- ⌨️ **Keyboard Navigation** - Intuitive vim-like keybindings for browsing and reading.
- 🔐 **SSH Server** - Self-hosted SSH server with automatic host key generation.
- 🛡️ **Post-Quantum Crypto** - Key exchange is restricted to hybrid ML-KEM-768 + X25519 (classical-only clients are refused), and the server has an ML-DSA-65 host key.

## Demo

Connect to see it in action:
```bash
ssh resume.purelydysfunctional.com
```

## Installation

### Prerequisites

- Go 1.27 or later (needed for `crypto/mldsa`)
- SSH client (for testing)

### Build from Source

```bash
# Clone the repository
git clone https://github.com/vinayakankugoyal/sshresume.git
cd sshresume

# Install dependencies
make install

# Build the binary
make build
```

The binary will be available at `bin/sshresume`.

### Build for Linux AMD64

```bash
make build-linux-amd64
```

The binary will be available at `bin/linux/amd64/sshresume`.

## Usage

### Running the Server

```bash
# Run with default settings (localhost:23234)
./bin/sshresume

# Or use make
make run

# Development mode with go run
make dev
```

### Command Line Options

```bash
./bin/sshresume [options]

Options:
  -host string
        address to bind to (default "localhost")
  -port string
        port to bind to (default "23234")
  -dir string
        path to content directory (default "./")
```

## Configuration

The application is configured by pointing it to a directory containing your markdown files using the `-dir` flag.

### Organizing Content

The UI will automatically generate a navigation tree based on the directory structure.

- **Directories** become expandable nodes in the sidebar.
- **Markdown files (`.md`)** become selectable items.
- Hidden files/folders (starting with `.`) are ignored.
- Items are sorted with directories first, then files alphabetically.

**Example Structure:**
```
content/
├── 01-About.md
├── 02-Experience/
│   ├── Job1.md
│   └── Job2.md
├── 03-Projects/
│   ├── ProjectA.md
│   └── ProjectB.md
└── 04-Contact.md
```

To run with this structure:
```bash
./bin/sshresume -dir ./content
```

## Keyboard Shortcuts

| Key | Action |
| :--- | :--- |
| `Tab` | Toggle focus between Sidebar and Content |
| `q` / `Ctrl+C` | Quit |

### Sidebar Navigation (When Focused)
| Key | Action |
| :--- | :--- |
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |
| `Enter` / `Space` | Expand directory / Open file |

### Content Navigation (When Focused)
| Key | Action |
| :--- | :--- |
| `j` / `↓` | Scroll down |
| `k` / `↑` | Scroll up |
| `d` / `u` | Page down / Page up |

## Development

### Development Commands

```bash
# Format code
make fmt

# Run linter (requires golangci-lint)
make lint

# Clean build artifacts
make clean
```

## Post-Quantum Cryptography

The server only negotiates post-quantum algorithms (see `pkg/pqcrypto`):

| Category     | Allowed                                                   |
|--------------|-----------------------------------------------------------|
| Key exchange | `mlkem768x25519-sha256` (hybrid ML-KEM-768 + X25519)      |
| Ciphers      | `chacha20-poly1305@openssh.com`, `aes256-gcm@openssh.com` |
| MACs         | `hmac-sha2-512-etm@openssh.com`, `hmac-sha2-256-etm@openssh.com` |

Clients need **OpenSSH 9.9 or newer**. Older clients fail with `no matching key exchange method found`.

The server has two host keys. **ML-DSA-65** (`.ssh/id_mldsa65`) is post-quantum, and clients that support it can verify it. **Ed25519** (`.ssh/id_ed25519`) is there because stock OpenSSH (as of 10.3) cannot verify ML-DSA host keys yet. The client chooses which key to check. Once OpenSSH supports ML-DSA, the Ed25519 key can be removed. Either way, recorded sessions stay safe, because session secrecy comes from the ML-KEM key exchange, not the host key.

## SSH Host Key

On first run, the server generates both host keys in `.ssh/` if they do not exist:

- `id_mldsa65` holds the 32-byte ML-DSA-65 seed in a PEM block (OpenSSH has no private key format for ML-DSA yet). `id_mldsa65.pub` has the public key in `authorized_keys` format.
- `id_ed25519` and `id_ed25519.pub` are a standard OpenSSH key pair.

Keep the `.ssh` directory across restarts, so returning visitors do not get "host key changed" warnings.

## Deployment

1. Build the binary for your target platform.
2. Copy the binary and your content folder to your server.
3. Run the binary with appropriate host and port settings, pointing it to your content folder.
4. Configure your firewall to allow traffic on the SSH port.

### Example Systemd Service

```ini
[Unit]
Description=SSH Resume Server
After=network.target

[Service]
Type=simple
User=youruser
WorkingDirectory=/path/to/sshresume
ExecStart=/path/to/sshresume/bin/sshresume -host 0.0.0.0 -port 23234 -dir /path/to/content
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

## Technologies Used

- [Go](https://golang.org/)
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Glamour](https://github.com/charmbracelet/glamour) - Markdown rendering
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Wish](https://github.com/charmbracelet/wish) - SSH server
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components

## License

This project is open source and available under the MIT License.

## Author

**Vinayak Goyal**
- Email: vinayaklovespizza@gmail.com
- GitHub: [github.com/vinayakankugoyal](https://github.com/vinayakankugoyal)
- LinkedIn: [linkedin.com/in/vinayakgoyal](https://linkedin.com/in/vinayakgoyal)