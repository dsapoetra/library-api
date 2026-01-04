# Library Management System API

A comprehensive RESTful API for managing a book library system built with Go, Echo framework, and PostgreSQL.

## Features

- **Author Management**: Create, read, update, and delete authors
- **Book Management**: Complete CRUD operations for books with author associations
- **Member Management**: Manage library members with automatic membership ID generation
- **Borrowing System**: Track book borrowings with automatic fine calculation for overdue returns
- **Transaction Management**: Ensure data consistency with database transactions
- **Health Check**: Monitor API availability

## Tech Stack

- **Language**: Go 1.24
- **Web Framework**: Echo v4
- **Database**: PostgreSQL 15
- **Environment Management**: godotenv
- **Database Driver**: lib/pq

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go           # Application entry point
├── config/
│   └── config.go             # Configuration management
├── db/
│   ├── migrations/           # Database migration files
│   │   ├── 001_create_tables.up.sql
│   │   └── 001_create_tables.down.sql
│   └── seeds/
│       └── seed.sql          # Sample data
├── handlers/                 # HTTP request handlers
│   ├── author_handler.go
│   ├── book_handler.go
│   ├── member_handler.go
│   └── borrowing_handler.go
├── models/                   # Data models
│   ├── author.go
│   ├── book.go
│   ├── member.go
│   └── borrowing.go
├── repository/               # Database operations
│   ├── author_repository.go
│   ├── book_repository.go
│   ├── member_repository.go
│   └── borrowing_repository.go
├── scripts/                  # Helper scripts
│   ├── migrate.sh
│   └── seed.sh
├── docker-compose.yml
├── Dockerfile
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.24 or higher
- PostgreSQL 15 or higher
- Docker and Docker Compose (optional)

### Local Development Setup

1. **Clone the repository**

```bash
git clone <repository-url>
cd aws-learn-postgre
```

2. **Set up environment variables**

```bash
cp .env.example .env
# Edit .env with your database credentials
```

3. **Install dependencies**

```bash
go mod download
```

4. **Start PostgreSQL** (if not using Docker)

```bash
# Using Docker
docker run --name library_postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=library_db \
  -p 5432:5432 \
  -d postgres:15-alpine
```

5. **Run migrations**

```bash
chmod +x scripts/migrate.sh
./scripts/migrate.sh
```

6. **Seed the database** (optional)

```bash
chmod +x scripts/seed.sh
./scripts/seed.sh
```

7. **Run the application**

```bash
go run cmd/api/main.go
```

The API will be available at `http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com`

### Using Docker Compose

1. **Start all services**

```bash
docker-compose up -d
```

2. **Run migrations**

```bash
docker-compose exec postgres psql -U postgres -d library_db -f /docker-entrypoint-initdb.d/migrations/001_create_tables.up.sql
```

3. **Seed the database** (optional)

```bash
docker-compose exec api sh -c "PGPASSWORD=postgres psql -h postgres -U postgres -d library_db -f db/seeds/seed.sql"
```

4. **View logs**

```bash
docker-compose logs -f api
```

5. **Stop services**

```bash
docker-compose down
```

## API Endpoints

### Health Check

- `GET /health` - Check API health status

### Authors

- `GET /api/v1/authors` - Get all authors
- `GET /api/v1/authors/:id` - Get author by ID
- `POST /api/v1/authors` - Create new author
- `PUT /api/v1/authors/:id` - Update author
- `DELETE /api/v1/authors/:id` - Delete author

### Books

- `GET /api/v1/books` - Get all books with author information
- `GET /api/v1/books/:id` - Get book by ID
- `POST /api/v1/books` - Create new book
- `PUT /api/v1/books/:id` - Update book
- `DELETE /api/v1/books/:id` - Delete book

### Members

- `GET /api/v1/members` - Get all members
- `GET /api/v1/members/:id` - Get member by ID
- `POST /api/v1/members` - Create new member
- `PUT /api/v1/members/:id` - Update member
- `DELETE /api/v1/members/:id` - Delete member

### Borrowings

- `GET /api/v1/borrowings` - Get all borrowings
- `GET /api/v1/borrowings/:id` - Get borrowing by ID
- `GET /api/v1/borrowings/member/:memberID` - Get all borrowings by member
- `POST /api/v1/borrowings` - Borrow a book
- `PUT /api/v1/borrowings/:id/return` - Return a book
- `DELETE /api/v1/borrowings/:id` - Delete borrowing record

## Example API Usage

### Create an Author

```bash
curl -X POST http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com/api/v1/authors \
  -H "Content-Type: application/json" \
  -d '{
    "name": "J.K. Rowling",
    "bio": "British author, best known for the Harry Potter series",
    "country": "United Kingdom",
    "birth_date": "1965-07-31"
  }'
```

### Create a Book

```bash
curl -X POST http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com/api/v1/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Harry Potter and the Philosopher'\''s Stone",
    "isbn": "978-0747532699",
    "author_id": 1,
    "publication_year": 1997,
    "genre": "Fantasy",
    "total_copies": 5,
    "description": "The first novel in the Harry Potter series"
  }'
```

### Create a Member

```bash
curl -X POST http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com/api/v1/members \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@email.com",
    "phone": "+1234567890",
    "address": "123 Main St, New York, NY"
  }'
```

### Borrow a Book

```bash
curl -X POST http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com/api/v1/borrowings \
  -H "Content-Type: application/json" \
  -d '{
    "book_id": 1,
    "member_id": 1
  }'
```

### Return a Book

```bash
curl -X PUT http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com/api/v1/borrowings/1/return
```

## Database Schema

### Authors Table

- `id` - Primary key
- `name` - Author name
- `bio` - Biography
- `country` - Country of origin
- `birth_date` - Date of birth
- `created_at`, `updated_at` - Timestamps

### Books Table

- `id` - Primary key
- `title` - Book title
- `isbn` - Unique ISBN number
- `author_id` - Foreign key to authors
- `publication_year` - Year published
- `genre` - Book genre
- `total_copies` - Total number of copies
- `available_copies` - Currently available copies
- `description` - Book description
- `created_at`, `updated_at` - Timestamps

### Members Table

- `id` - Primary key
- `first_name`, `last_name` - Member name
- `email` - Unique email address
- `phone` - Contact number
- `address` - Physical address
- `membership_id` - Unique membership ID (auto-generated)
- `join_date` - Date joined
- `status` - Account status (active, inactive, suspended)
- `created_at`, `updated_at` - Timestamps

### Borrowings Table

- `id` - Primary key
- `book_id` - Foreign key to books
- `member_id` - Foreign key to members
- `borrow_date` - Date borrowed
- `due_date` - Date due (14 days from borrow)
- `return_date` - Actual return date
- `status` - Borrowing status (borrowed, returned, overdue)
- `fine` - Late return fine (0.50 per day)
- `created_at`, `updated_at` - Timestamps

## AWS Deployment

### Option 1: AWS Elastic Beanstalk

1. **Install EB CLI**

```bash
pip install awsebcli
```

2. **Initialize Elastic Beanstalk**

```bash
eb init -p docker library-api
```

3. **Create environment**

```bash
eb create library-api-env
```

4. **Set environment variables**

```bash
eb setenv DB_HOST=your-rds-endpoint \
  DB_PORT=5432 \
  DB_USER=postgres \
  DB_PASSWORD=your-password \
  DB_NAME=library_db \
  SERVER_PORT=8080
```

5. **Deploy**

```bash
eb deploy
```

### Option 2: AWS ECS with Fargate

1. **Build and push Docker image to ECR**

```bash
# Create ECR repository
aws ecr create-repository --repository-name library-api

# Login to ECR
aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin <account-id>.dkr.ecr.us-east-1.amazonaws.com

# Build and tag image
docker build -t library-api .
docker tag library-api:latest <account-id>.dkr.ecr.us-east-1.amazonaws.com/library-api:latest

# Push image
docker push <account-id>.dkr.ecr.us-east-1.amazonaws.com/library-api:latest
```

2. **Create RDS PostgreSQL instance**

```bash
aws rds create-db-instance \
  --db-instance-identifier library-db \
  --db-instance-class db.t3.micro \
  --engine postgres \
  --master-username postgres \
  --master-user-password YourPassword \
  --allocated-storage 20
```

3. **Create ECS Task Definition and Service** (use AWS Console or CloudFormation)

### Option 3: AWS Lambda with API Gateway

For serverless deployment, you'll need to adapt the Echo application to work with AWS Lambda using the aws-lambda-go library.

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| DB_HOST | PostgreSQL host | localhost |
| DB_PORT | PostgreSQL port | 5432 |
| DB_USER | Database user | postgres |
| DB_PASSWORD | Database password | postgres |
| DB_NAME | Database name | library_db |
| SERVER_PORT | API server port | 8080 |

## Business Logic

### Borrowing System

- Members can only borrow books if they have an "active" status
- Books can only be borrowed if available copies > 0
- Loan period is 14 days from the borrow date
- Late returns incur a fine of $0.50 per day
- When a book is borrowed, available_copies decrements automatically
- When a book is returned, available_copies increments automatically
- All borrowing operations use database transactions to ensure data consistency

## Testing

Run the health check:

```bash
curl http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com/health
```

Expected response:
```json
{
  "status": "healthy",
  "message": "Library Management API is running"
}
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License.

## Support

For issues and questions, please create an issue in the GitHub repository.
