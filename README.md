# API Gateway - Golang Fiber Project

A high-performance API Gateway built with Go and the Fiber web framework. This gateway serves as the entry point for client requests, routing them to appropriate backend services, including GraphQL endpoints and gRPC microservices like the Archetype service.

## Features

- 🚀 High-performance HTTP server using Fiber
- 🛡️ Security middleware (CORS, Helmet)
- 📝 Request logging
- 🔄 Automatic recovery from panics
- 🌍 Environment variable configuration
- 📊 Health check endpoint
- 🔗 RESTful API endpoints
- 🌐 GraphQL endpoint routing
- 📡 gRPC service integration

## Prerequisites

- Go 1.21 or higher
- Git

## Installation

1. Clone the repository:

```bash
git clone <your-repo-url>
cd api-gateway_ms
```

2. Install dependencies:

```bash
go mod tidy
```

3. Create environment file:

```bash
cp .env.example .env
```

4. Run the application:

```bash
go run main.go
```

The server will start on `http://localhost:3000`

## Environment Variables

Create a `.env` file in the root directory with the following variables:

```env
PORT=3000
APP_NAME=API Gateway
APP_ENV=development
```

## API Endpoints

### Health Check

- **GET** `/api/v1/health` - Check if the API is running

### Users (Example CRUD)

- **GET** `/api/v1/users` - Get all users
- **GET** `/api/v1/users/:id` - Get user by ID
- **POST** `/api/v1/users` - Create a new user
- **PUT** `/api/v1/users/:id` - Update user by ID
- **DELETE** `/api/v1/users/:id` - Delete user by ID

### GraphQL Endpoint

- **POST/GET** `/graphql` - GraphQL endpoint for querying backend services

  - This endpoint forwards requests to the appropriate GraphQL server, allowing clients to interact with GraphQL APIs for services like user management, archetype data, etc.
  - Example Query:
    ```graphql
    query {
      archetypes {
        id
        name
        mantra
      }
    }
    ```
  - Example Mutation:
    ```graphql
    mutation {
      takeQuiz(input: { answers: [{ questionId: "1", answerId: "a1" }] }) {
        id
        result {
          primaryMode {
            description
          }
        }
      }
    }
    ```

- **GET** `/playground` - GraphQL Playground for interactive query testing
  - Access this endpoint in a browser to use the GraphQL Playground interface for testing queries and mutations.

### gRPC Integration

The API Gateway can also act as a client to gRPC microservices, translating HTTP requests into gRPC calls to backend services like the Archetype Microservice. While direct gRPC endpoints are not exposed to clients, the gateway handles RESTful requests and internally communicates with gRPC servers.

#### Supported gRPC Services (via RESTful endpoints):

The following functionalities are available through RESTful endpoints that map to gRPC calls to the Archetype Microservice:

- **GET** `/api/v1/archetypes` - Retrieves a list of all archetypes (maps to gRPC `GetArchetypes`)
  - **Response**: JSON array of archetype summaries
- **GET** `/api/v1/archetypes/:id` - Fetches detailed information about a specific archetype (maps to gRPC `GetArchetype`)
  - **Response**: JSON object with detailed archetype data
- **GET** `/api/v1/quiz/active` - Retrieves the currently active quiz (maps to gRPC `GetActiveQuiz`)
  - **Response**: JSON object with quiz details
- **POST** `/api/v1/quiz/start` - Starts a new quiz session for a user (maps to gRPC `StartQuiz`)
  - **Request Body**: `{ "quizId": "string", "userId": "string" }`
  - **Response**: JSON object with quiz session details
- **POST** `/api/v1/quiz/check` - Submits answers for a quiz question (maps to gRPC `CheckQuestion`)
  - **Request Body**: `{ "takeQuizId": "string", "questionNo": number, "answers": [{ "answerNo": number, "intensity": number }] }`
  - **Response**: JSON object with updated quiz session
- **POST** `/api/v1/quiz/finish` - Completes a quiz session and returns results (maps to gRPC `FinishQuiz`)
  - **Request Body**: `{ "takeQuizId": "string" }`
  - **Response**: JSON object with final quiz results including archetype matches

## Example Usage

### Get all archetypes (via gRPC)

```bash
curl http://localhost:3000/api/v1/archetypes
```

### Start a quiz (via gRPC)

```bash
curl -X POST http://localhost:3000/api/v1/quiz/start \
  -H "Content-Type: application/json" \
  -d '{"quizId": "1", "userId": "user123"}'
```

### GraphQL Query for Archetypes

```bash
curl -X POST http://localhost:3000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "query { archetypes { id name mantra } }"}'
```

## Project Structure

```
.
├── main.go          # Main application file
├── go.mod           # Go module file
├── go.sum           # Go dependencies checksum
├── .env.example     # Environment variables example
└── README.md        # Project documentation
```

## Middleware

The application includes the following middleware:

- **Recovery**: Automatically recovers from panics
- **Logger**: Logs all HTTP requests
- **Helmet**: Adds security headers
- **CORS**: Handles Cross-Origin Resource Sharing

## Development

To run in development mode with auto-reload, you can use tools like `air`:

```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run with auto-reload
air
```

## Building for Production

```bash
# Build the binary
go build -o api-gateway_ms main.go

# Run the binary
./api-gateway_ms
```

## Docker Support

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 3000
CMD ["./main"]
```

Build and run with Docker:

```bash
docker build -t api-gateway_ms .
docker run -p 3000:3000 api-gateway_ms
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License.
