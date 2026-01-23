# ShortURL Service

A high-performance URL shortener service built with Go, Gin framework, and Redis caching.

## Features

- **URL Shortening**: Convert long URLs into short, easy-to-share links
- **High Performance**: Optimized with Redis caching for fast access
- **RESTful API**: Clean and simple API endpoints
- **Snowflake ID**: Generate unique short IDs using Snowflake algorithm
- **Database Support**: Persistent storage with database integration
- **Configurable**: YAML-based configuration for easy setup

## Tech Stack

- **Go 1.25.5**: Backend language
- **Gin 1.11.0**: HTTP web framework
- **Redis**: Caching layer
- **Snowflake**: Unique ID generation
- **YAML**: Configuration management

## Installation

1. Clone the repository:

```bash
git clone https://github.com/HuckOps/shorturl.git
cd shorturl
```

2. Install dependencies:

```bash
go mod download
```

3. Copy and configure the config file:

```bash
cp config.yaml.example config.yaml
```

Edit `config.yaml` with your database and Redis settings.

## Usage

### Run the Service

```bash
go run main.go --config=config.yaml
```

## Configuration

Example `config.yaml`:

```yaml
mysql_dsn:

redis:
  addr:
  password:
  DB:

machine_id:

shouturl_entrance:
  protocol:
  host:
```

## License

MIT
