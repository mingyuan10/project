# Your Project

A Go API project following the standard Go project layout.

## Project Structure

- `/cmd` - Main applications
- `/internal` - Private application and library code
- `/pkg` - Public library code
- `/api` - OpenAPI/Swagger specs, JSON schema files, protocol definition files
- `/configs` - Configuration file templates or default configs
- `/scripts` - Scripts to perform various build, install, analysis, etc operations
- `/deployments` - IaaS, PaaS, system and container orchestration deployment configurations and templates
- `/test` - Additional external test apps and test data
- `/docs` - Design and user documents
- `/tools` - Supporting tools for this project
- `/data` - Data storage
- `/web` - Web resources (static files, frontend, etc.)

## Getting Started

1. Clone the repository
2. Build the application:
   - Using Make: `make build`
   - Or using Go: `go build -o api-server .`
3. Run the application:
   - Using Make: `make run`
   - Or directly: `./api-server serve --config ./configs/config.dev.yaml`
4. The API will be available at `http://localhost:8080` (depending on configuration)

## Configuration

Configuration files are located in the `/configs` directory:
- `config.yaml` - Default configuration
- `config.dev.yaml` - Development configuration
- `config.prod.yaml` - Production configuration

## API Endpoints

- `GET /` - Welcome message
- `GET /health` - Health check

## License

[Your License]
