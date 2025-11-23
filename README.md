# FILKOM Arcade Backend

Custom PocketBase backend for FILKOM Arcade with integrated Brawijaya University (UB) authentication.

## 📋 Overview

This is a modified PocketBase application that extends the standard PocketBase functionality with UB authentication. Students can authenticate using their UB credentials (email or NIM) instead of creating separate accounts.

## 🔑 Key Features

- **UB Authentication**: Login with UB email or NIM
- **Auto User Creation**: Automatically creates user accounts on first login
- **Standard PocketBase**: All standard PocketBase features are available
- **RESTful API**: Full REST API for all collections
- **Admin Dashboard**: Web-based admin interface at `/_/`

## 📦 Prerequisites

Make sure you have the following installed:

- **Go 1.23+** - [Download](https://go.dev/dl/)
- **Git** - For version control

## 🚀 Quick Start

### 1. Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd filkom-arcade-be

# Install dependencies
go mod download
```

### 2. Build the Application

#### 🐧 Linux / macOS

```bash
# Build
go build -o pocketbase-ub .

# OR use Makefile
make build
```

#### 🪟 Windows

```cmd
# Build (Command Prompt or PowerShell)
go build -o pocketbase-ub.exe .
```

> **Note**: If you're on Linux/macOS and want to build for Windows developers:
>
> ```bash
> GOOS=windows GOARCH=amd64 go build -o pocketbase-ub.exe .
> ```

### 3. Run the Application

#### 🐧 Linux / macOS

```bash
./pocketbase-ub serve

# OR use Makefile
make run
```

#### 🪟 Windows

```cmd
# Command Prompt or PowerShell
.\pocketbase-ub.exe serve
```

The server will start at: **http://127.0.0.1:8090**

- **REST API**: http://127.0.0.1:8090/api/
- **Admin Dashboard**: http://127.0.0.1:8090/_/

### 3. First Time Setup

On first run, visit the Admin Dashboard to create your admin account:
http://127.0.0.1:8090/_/

## 🔐 Authentication

### UB Authentication Endpoint

**Endpoint**: `POST /api/collections/users/auth-with-ub`

**Request**:

```json
{
  "identity": "student@ub.ac.id", // or use NIM: "225150200111999"
  "password": "your_ub_password"
}
```

**Response** (Success):

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "record": {
    "id": "RECORD_ID",
    "email": "student@ub.ac.id",
    "nim": "225150200111999",
    "name": "Student Full Name",
    "username": "225150200111999",
    "verified": true
  }
}
```

**Response** (Error):

```json
{
  "code": 400,
  "message": "Invalid UB credentials",
  "data": {}
}
```

### Using the Auth Token

After successful authentication, include the token in subsequent requests:

```
Authorization: Bearer YOUR_TOKEN_HERE
```

**Example**:

```bash
curl http://127.0.0.1:8090/api/collections/bookings/records \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## 📁 Project Structure

```
filkom-arcade-be/
├── main.go              # Application entry point
├── ub_auth.go           # UB authentication handler
├── go.mod               # Go module definition
├── go.sum               # Go dependencies lockfile
├── Makefile             # Build automation
├── .gitignore           # Git ignore rules
├── pb_data/             # PocketBase data directory (auto-generated)
│   ├── data.db          # Main database
│   ├── logs.db          # Logs database
│   └── storage/         # File uploads
├── pb_migrations/       # Database migrations
└── pocketbase-ub        # Compiled binary (generated)
```

## 🛠️ Development

### Available Commands

#### 🐧 Linux / macOS (with Makefile)

```bash
# Install and update dependencies
make deps

# Build the binary
make build

# Build and run the server
make run

# Clean build artifacts
make clean
```

#### Manual Build (All Platforms)

**Linux / macOS:**

```bash
# Build
go build -o pocketbase-ub .

# Run
./pocketbase-ub serve

# Build with optimizations (for production)
go build -ldflags="-s -w" -o pocketbase-ub .
```

**Windows:**

```cmd
# Build
go build -o pocketbase-ub.exe .

# Run
.\pocketbase-ub.exe serve

# Build with optimizations (for production)
go build -ldflags="-s -w" -o pocketbase-ub.exe .
```

### Cross-Platform Building

Build for other platforms from your current OS:

```bash
# Build for Linux (from Windows/macOS)
GOOS=linux GOARCH=amd64 go build -o pocketbase-ub .

# Build for Windows (from Linux/macOS)
GOOS=windows GOARCH=amd64 go build -o pocketbase-ub.exe .

# Build for macOS (from Linux/Windows)
GOOS=darwin GOARCH=amd64 go build -o pocketbase-ub .
```

### Making Changes

1. **Modify Code**: Edit `main.go`, `ub_auth.go`, or create new files
2. **Rebuild**: Run `make build` or `go build -o pocketbase-ub .`
3. **Restart Server**: Stop and restart `./pocketbase-ub serve`

### Adding New Endpoints

Edit `main.go` and add your routes in the `OnServe().BindFunc()`:

```go
app.OnServe().BindFunc(func(e *core.ServeEvent) error {
    // Existing UB auth route
    e.Router.POST("/api/collections/users/auth-with-ub", handleUBAuth(app))

    // Add your new routes here
    e.Router.GET("/api/custom-endpoint", yourHandlerFunc(app))

    return e.Next()
})
```

## 🗄️ Database Collections

The application uses these main collections:

- **users** - User accounts

  - `email` - User email
  - `nim` - Student ID number
  - `name` - Full name
  - `username` - Username (same as NIM)

- **game_devices** - Game device information
- **device_units** - Individual device units
- **time_slots** - Available time slots
- **bookings** - Booking records

> You can manage collections through the Admin Dashboard at `/_/`

## 🔧 Configuration

### Environment Variables

You can configure PocketBase using environment variables or command-line flags:

```bash
# Custom port
./pocketbase-ub serve --http=127.0.0.1:8080

# Enable dev mode (shows detailed logs)
./pocketbase-ub serve --dev

# Custom data directory
./pocketbase-ub serve --dir=/path/to/pb_data
```

### Common Flags

- `--http` - HTTP server address (default: `127.0.0.1:8090`)
- `--dev` - Enable development mode with detailed logs
- `--dir` - PocketBase data directory (default: `pb_data`)

## 🧪 Testing

### Using Postman

1. **Create new request**: `POST http://127.0.0.1:8090/api/collections/users/auth-with-ub`
2. **Set Header**: `Content-Type: application/json`
3. **Set Body** (raw JSON):
   ```json
   {
     "identity": "your.email@ub.ac.id",
     "password": "your_password"
   }
   ```
4. **Send** and copy the token from response

### Using cURL

```bash
# Test UB authentication
curl -X POST http://127.0.0.1:8090/api/collections/users/auth-with-ub \
  -H "Content-Type: application/json" \
  -d '{
    "identity": "student@ub.ac.id",
    "password": "your_password"
  }'

# Test with token
curl http://127.0.0.1:8090/api/collections/bookings/records \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## 📚 PocketBase Documentation

For standard PocketBase features and API documentation:

- **Official Docs**: https://pocketbase.io/docs/
- **API Reference**: https://pocketbase.io/docs/api-records/
- **JS SDK**: https://github.com/pocketbase/js-sdk

## 🐛 Troubleshooting

### "command not found: go"

Install Go from https://go.dev/dl/ and add it to your PATH.

### "exec format error: ./pocketbase-ub"

You're trying to run a binary compiled for a different platform. Rebuild:

```bash
make build
```

### Port already in use

Change the port:

```bash
./pocketbase-ub serve --http=127.0.0.1:8091
```

### Migration errors

If you encounter migration errors, backup your `pb_data` directory and try:

```bash
./pocketbase-ub migrate
```

## 🤝 Team Collaboration

### Sharing Database Schema

When you make changes to collections in the Admin Dashboard:

1. **Export migrations**: Migrations are auto-generated in `pb_migrations/`
2. **Commit migrations**: Add and commit the migration files to git
3. **Team members pull**: Others pull and run the app (migrations apply automatically)

### Important Notes

⚠️ **Do NOT commit**:

- `pb_data/` - Contains local database and uploaded files
- `pocketbase-ub` - Compiled binary
- `go.sum` - Auto-generated (optional to commit)

✅ **DO commit**:

- All `.go` files
- `go.mod`
- `pb_migrations/` - Database migrations
- `Makefile`, `.gitignore`, `README.md`

## 📝 License

[Your License Here]

## 👥 Contributors

- [Your Team Members]

## 📞 Support

For issues or questions, contact the development team or create an issue in the repository.

---

**Happy Coding! 🚀**
