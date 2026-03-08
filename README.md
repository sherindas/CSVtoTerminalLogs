# CSV Log Generator

A full-stack application with Go backend and HTML frontend for processing CSV files and generating downloadable logs in TXT or PDF format.

## Features

- Upload CSV files through web interface
- Process CSV data and generate terminal-style logs
- Download logs in TXT or PDF format
- Real-time status updates
- Clean, responsive web interface

## Project Structure

```
csv-log-generator/
├── backend/           # Go API server
│   ├── main.go       # Main server file
│   ├── go.mod        # Go dependencies
│   ├── uploads/      # Uploaded CSV files
│   └── output/       # Generated log files
├── frontend/         # HTML frontend
│   └── index.html    # Web interface
└── README.md
```

## Prerequisites (Ubuntu)

### 1. Install Go

```bash
# Download and install Go
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# Add Go to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Verify installation
go version
```

### 2. Install Python (for frontend server)

```bash
# Python is usually pre-installed on Ubuntu, but if not:
sudo apt update
sudo apt install python3 python3-pip

# Verify installation
python3 --version
```

### 3. Install Git (if not already installed)

```bash
sudo apt update
sudo apt install git
```

## Installation & Setup

### 1. Clone the Repository

```bash
git clone <your-repository-url>
cd csv-log-generator
```

### 2. Setup Backend (Go Server)

```bash
# Navigate to backend directory
cd backend

# Download dependencies
go mod tidy

# Create necessary directories
mkdir -p uploads output

# Run the backend server
go run main.go
```

The backend server will start on `http://localhost:8080`

### 3. Setup Frontend (in a new terminal)

```bash
# Navigate to frontend directory (from project root)
cd frontend

# Start the frontend server
python3 -m http.server 4200
```

The frontend will be available at `http://localhost:4200`

## Usage

1. **Open your browser** and navigate to `http://localhost:4200`

2. **Upload CSV File**:
   - Click "Choose File" and select a CSV file
   - Click "Upload File" button
   - Wait for success confirmation

3. **Generate Logs**:
   - Choose output format (TXT or PDF)
   - Click "Generate Logs" button
   - Wait for processing to complete

4. **Download Results**:
   - Click "Download Generated File" button
   - The file will be downloaded to your default download folder

## API Endpoints

The Go backend provides the following REST API endpoints:

- `POST /api/upload` - Upload CSV file
- `POST /api/generate-logs` - Process CSV and generate logs
- `GET /api/download/:filename` - Download generated log file

## Development

### Backend Development

The main CSV processing logic is in the `processCSVFile` function in `backend/main.go`. You can customize this function to implement your specific CSV processing requirements.

```go
func processCSVFile(filename string) ([]LogEntry, error) {
    // Your custom CSV processing logic here
    // Return log entries that will be written to the output file
}
```

### Frontend Development

The frontend is a simple HTML file with vanilla JavaScript. You can modify `frontend/index.html` to customize the user interface.

## Production Deployment

### Using systemd (recommended)

1. **Create backend service file**:

```bash
sudo nano /etc/systemd/system/csv-log-backend.service
```

Add the following content:

```ini
[Unit]
Description=CSV Log Generator Backend
After=network.target

[Service]
Type=simple
User=your-username
WorkingDirectory=/path/to/csv-log-generator/backend
ExecStart=/usr/local/go/bin/go run main.go
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

2. **Create frontend service file**:

```bash
sudo nano /etc/systemd/system/csv-log-frontend.service
```

Add the following content:

```ini
[Unit]
Description=CSV Log Generator Frontend
After=network.target

[Service]
Type=simple
User=your-username
WorkingDirectory=/path/to/csv-log-generator/frontend
ExecStart=/usr/bin/python3 -m http.server 4200
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

3. **Enable and start services**:

```bash
sudo systemctl daemon-reload
sudo systemctl enable csv-log-backend csv-log-frontend
sudo systemctl start csv-log-backend csv-log-frontend

# Check status
sudo systemctl status csv-log-backend
sudo systemctl status csv-log-frontend
```

### Using Docker (alternative)

1. **Create Dockerfile for backend**:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY backend/ .
RUN go mod tidy && go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
```

2. **Create docker-compose.yml**:

```yaml
version: '3.8'
services:
  backend:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./backend/uploads:/root/uploads
      - ./backend/output:/root/output
  
  frontend:
    image: python:3.9-alpine
    working_dir: /app
    volumes:
      - ./frontend:/app
    ports:
      - "4200:4200"
    command: python -m http.server 4200
```

## Troubleshooting

### Common Issues

1. **Port already in use**:
   ```bash
   # Check what's using the port
   sudo lsof -i :8080
   sudo lsof -i :4200
   
   # Kill the process if needed
   sudo kill -9 <PID>
   ```

2. **Permission denied errors**:
   ```bash
   # Make sure directories are writable
   chmod 755 backend/uploads backend/output
   ```

3. **Go command not found**:
   ```bash
   # Make sure Go is in your PATH
   echo $PATH
   which go
   
   # Re-add to PATH if needed
   export PATH=$PATH:/usr/local/go/bin
   ```

4. **CORS errors in browser**:
   - Make sure both servers are running
   - Check that frontend is accessing `http://localhost:8080` for API calls

### Logs

- Backend logs are displayed in the terminal where you run `go run main.go`
- Frontend server logs are displayed in the terminal where you run the Python server
- Check browser developer console for frontend JavaScript errors

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is open source and available under the [MIT License](LICENSE).