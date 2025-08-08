# S3 Bucket Migration Tool

A web-based application for migrating data between S3 buckets with support for AWS S3 and all S3-compatible storage providers including MinIO, DigitalOcean Spaces, Wasabi, Cloudflare R2, and others.

![S3 Migration Tool](https://img.shields.io/badge/Go-1.21-blue.svg)
![React](https://img.shields.io/badge/React-18-blue.svg)
![License](https://img.shields.io/badge/License-MIT-green.svg)

## Features

- 🌐 **Universal S3 Compatibility** - Works with AWS S3 and all S3-compatible storage providers
- 🌲 **File Tree Visualization** - Browse source bucket contents in an organized tree structure
- ✅ **Connection Validation** - Test both source and destination bucket configurations before migration
- ⏸️ **Resumable Migrations** - Pause and resume migrations at any time
- 📊 **Real-time Progress** - Live progress tracking with file-level status updates
- 📝 **Migration History** - Track all migration jobs with detailed statistics
- 🔄 **Retry Failed Files** - Automatically retry failed transfers
- 🎨 **Dark Theme UI** - Modern, responsive interface built with TailwindCSS
- 🐳 **Docker Ready** - Complete containerized deployment

## Architecture

- **Backend**: Go with Gorilla Mux router and AWS SDK v2
- **Frontend**: React with Axios and TailwindCSS
- **Deployment**: Docker with multi-stage builds
- **Proxy**: Nginx for API routing and static file serving

## Quick Start

### Prerequisites

- Docker and Docker Compose
- S3 bucket credentials (source and destination)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd s3-migrator
```

2. Start the application:
```bash
docker-compose up --build
```

3. Open your browser and navigate to `http://localhost:3000`

## Usage

### 1. Configure Source Bucket
- Enter your source S3 endpoint URL
- Provide access credentials (Access Key ID & Secret)
- Specify bucket name and region
- Click "Connect" to browse bucket contents

### 2. Configure Destination Bucket  
- Enter destination S3 endpoint URL
- Provide destination credentials
- Specify destination bucket name and region
- Click "Test Connection" to verify permissions

### 3. Start Migration
- Review the file tree from source bucket
- Ensure destination connection is validated
- Click "Start Migration" to begin the process

### 4. Monitor Progress
- View real-time migration progress
- See file-level status (pending, migrating, completed, failed)
- Pause/resume migration as needed
- Check migration history for past jobs

## Supported Storage Providers

- **AWS S3** - `https://s3.amazonaws.com` or regional endpoints
- **MinIO** - Your MinIO server endpoint
- **DigitalOcean Spaces** - `https://nyc3.digitaloceanspaces.com`
- **Wasabi** - `https://s3.wasabisys.com` or regional endpoints  
- **Cloudflare R2** - `https://<account-id>.r2.cloudflarestorage.com`
- **Google Cloud Storage** - S3-compatible API endpoints
- **Any S3-Compatible Storage** - Custom endpoints supported

## Configuration Examples

### AWS S3
```
Endpoint: https://s3.amazonaws.com
Region: us-east-1 (or your preferred region)
Access Key ID: YOUR_AWS_ACCESS_KEY
Secret Key: YOUR_AWS_SECRET_KEY
```

### MinIO
```
Endpoint: http://your-minio-server:9000
Region: us-east-1
Access Key ID: YOUR_MINIO_ACCESS_KEY  
Secret Key: YOUR_MINIO_SECRET_KEY
```

### Cloudflare R2
```
Endpoint: https://<account-id>.r2.cloudflarestorage.com
Region: auto
Access Key ID: YOUR_R2_ACCESS_KEY
Secret Key: YOUR_R2_SECRET_KEY
```

## Development

### Local Development Setup

1. **Backend Development**:
```bash
cd backend
go mod download
go run main.go migrate.go
```

2. **Frontend Development**:
```bash
cd frontend
npm install
npm start
```

### Project Structure

```
s3-migrator/
├── backend/                 # Go backend application
│   ├── main.go             # HTTP server and API routes
│   ├── migrate.go          # Migration logic and S3 operations
│   ├── go.mod              # Go module dependencies
│   └── Dockerfile          # Backend container config
├── frontend/               # React frontend application
│   ├── src/
│   │   ├── components/     # React components
│   │   │   ├── FileTree.js
│   │   │   ├── ConfigPanel.js
│   │   │   ├── MigrationProgress.js
│   │   │   └── MigrationHistory.js
│   │   └── App.js          # Main application component
│   ├── nginx.conf          # Nginx configuration
│   └── Dockerfile          # Frontend container config
├── docker-compose.yml      # Container orchestration
└── README.md
```

## API Endpoints

- `POST /migrate` - Start migration job
- `GET /migration/{id}/status` - Get job status
- `POST /migration/{id}/pause` - Pause migration
- `POST /migration/{id}/resume` - Resume migration
- `GET /migrations` - List all migrations
- `POST /list-bucket` - Get bucket file tree
- `POST /test-bucket` - Validate bucket connection
- `GET /health` - Health check

## Migration Features

### File-Level Tracking
Each file in the migration has individual status tracking:
- **Pending** - Queued for migration
- **Migrating** - Currently being transferred
- **Completed** - Successfully migrated
- **Failed** - Transfer failed with error details

### Resumable Jobs
- Migrations can be paused and resumed at any time
- Failed jobs can be retried from the last successful point
- Job state persists in memory during application runtime

### Progress Monitoring
- Real-time progress updates every 2 seconds
- Percentage completion calculation
- Success/failure statistics
- Error logging with detailed messages

## Security Considerations

- Credentials are only stored in memory during runtime
- No persistent storage of sensitive information
- HTTPS recommended for production deployments
- Consider using IAM roles instead of access keys when possible

## Troubleshooting

### Connection Issues
- Verify endpoint URLs are correct and accessible
- Check that credentials have proper permissions
- Ensure regions match your storage provider requirements
- Test with "Test Connection" before starting migration

### Migration Failures
- Check logs for specific error messages
- Verify destination bucket has write permissions
- Ensure sufficient storage space in destination
- Network timeouts may require retrying failed files

### Performance Optimization
- Migrations are processed file-by-file for reliability
- Large files may take longer to transfer
- Network bandwidth affects migration speed
- Consider running during off-peak hours for better performance

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

If you encounter any issues or have questions:
1. Check the troubleshooting section above
2. Review existing GitHub issues
3. Create a new issue with detailed information about your problem

---

**Note**: This tool is designed for reliable data migration between S3-compatible storage providers. Always test with a small subset of data before migrating large datasets, and ensure you have proper backups of your source data.