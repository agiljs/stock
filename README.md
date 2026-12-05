# StockFlow — Inventory Management System

StockFlow is a full-stack inventory management application designed to manage products, monitor stock levels, record stock movements, and process sales orders.

The application is built with Go, PostgreSQL, React, and TypeScript.

## Features

### Dashboard

- View total registered products.
- View active products.
- Monitor low-stock products (stock quantity of 10 or less).
- Calculate the estimated total inventory value.
- View products that require stock replenishment.

### Product Management

- View and search products by SKU or name.
- Paginate product records.
- Filter active, inactive, and low-stock products.
- Create new products.
- Update existing product information.
- Delete products while preserving inventory history constraints.

### Stock Management

- Increase or decrease product stock.
- Record every stock adjustment in stock movements.
- View product stock movement history.
- Validate stock quantities before applying adjustments.

### Order Management

- Create sales orders.
- Validate product SKUs and quantities.
- Calculate order totals using prices stored in the database.
- Automatically decrease stock when an order is created.
- View order details.
- Cancel orders and restore the corresponding stock quantities.

## Technology Stack

| Layer                | Technology     |
| -------------------- | -------------- |
| Frontend             | React          |
| Programming Language | TypeScript     |
| Build Tool           | Vite           |
| Styling              | CSS            |
| Backend              | Go             |
| HTTP Router          | Chi            |
| Database Driver      | pgx            |
| Database             | PostgreSQL 16  |
| Containerization     | Docker Compose |
| Frontend Testing     | Vitest         |
| Backend Testing      | Go Testing     |

## Project Structure

```text
stockflow/
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── handler/
│   │   ├── model/
│   │   ├── repository/
│   │   └── service/
│   ├── migrations/
│   │   ├── 001_create_tables.sql
│   │   └── 002_seed_data.sql
│   ├── .env.example
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── api/
│   │   ├── components/
│   │   ├── features/
│   │   ├── types/
│   │   ├── utils/
│   │   ├── App.tsx
│   │   └── main.tsx
│   └── package.json
├── .gitignore
├── docker-compose.yml
└── README.md
```

The actual environment file (`backend/.env`) is intentionally excluded from version control because it may contain sensitive credentials.

## Prerequisites

Make sure the following tools are installed:

- Git
- Go
- Node.js and npm
- Docker Desktop

## Getting Started

### 1. Clone the Repository

```bash
git clone <repository-url>
cd stockflow
```

### 2. Configure Environment Variables

The backend environment file is located at:

```text
backend/.env
```

Create your local environment file using the example template:

```powershell
Copy-Item .\backend\.env.example .\backend\.env
```

Configure the required environment variables in `backend/.env`.

The example file contains placeholders only. Replace them with the appropriate local configuration values.

**Important:** Do not commit `backend/.env` or share its credentials publicly.

### 3. Start PostgreSQL with Docker Compose

The `docker-compose.yml` file is located in the project root, while the environment file is located in `backend/`.

Run all Docker Compose commands from the project root.

**Start PostgreSQL:**

```bash
docker compose --env-file ./backend/.env up -d
```

**Check container status:**

```bash
docker compose --env-file ./backend/.env ps
```

**View PostgreSQL logs:**

```bash
docker compose --env-file ./backend/.env logs -f postgres
```

**Restart PostgreSQL:**

```bash
docker compose --env-file ./backend/.env restart postgres
```

**Stop the containers:**

```bash
docker compose --env-file ./backend/.env down
```

The PostgreSQL service is exposed on host port `5432`.

Make sure the container reports a healthy status before starting the backend.

### 4. Database Migrations and Seed Data

The project includes SQL initialization files:

- `001_create_tables.sql` — creates the database tables and indexes.
- `002_seed_data.sql` — inserts initial sample products and orders.

For a fresh PostgreSQL data volume, Docker can execute SQL files mounted into `/docker-entrypoint-initdb.d` during database initialization.

PostgreSQL only executes these initialization scripts when the data directory is first initialized. Existing volumes are not automatically migrated when new SQL files are added.

If the database already has an initialized data volume, apply any required migrations using the project's database migration process.

### 5. Run the Backend

Open a new terminal and navigate to the backend directory:

```bash
cd backend
```

Download dependencies:

```bash
go mod download
```

Start the API server:

```bash
go run ./cmd/api
```

The backend API runs at:

```text
http://localhost:8080
```

Run the backend from the `backend` directory so the application can load its local `.env` configuration.

### 6. Run the Frontend

Open another terminal and navigate to the frontend directory:

```bash
cd frontend
```

Install dependencies:

```bash
npm install
```

Start the development server:

```bash
npm run dev
```

The frontend runs at:

```text
http://localhost:5173
```

Vite proxies `/api` requests to the backend at `http://localhost:8080`.

## API Documentation

Base URL:

```text
http://localhost:8080/api
```

### Products

| Method | Endpoint         | Description       |
| ------ | ---------------- | ----------------- |
| GET    | `/products`      | Retrieve products |
| POST   | `/products`      | Create a product  |
| PUT    | `/products/{id}` | Update a product  |
| DELETE | `/products/{id}` | Delete a product  |

Example:

```http
GET /api/products?search=laptop&page=1&limit=10
```

Query parameters:

- `search`: Case-insensitive search by SKU or product name.
- `page`: Page number.
- `limit`: Number of records per page.

Example response:

```json
{
  "data": [],
  "page": 1,
  "limit": 10,
  "total": 0
}
```

Create a product:

```http
POST /api/products
Content-Type: application/json
```

```json
{
  "sku": "SKU-015",
  "name": "Wireless Mouse",
  "price": 150000,
  "stock": 25,
  "is_active": true
}
```

### Stock Movements

| Method | Endpoint                   | Description                     |
| ------ | -------------------------- | ------------------------------- |
| POST   | `/products/{id}/stock`     | Adjust product stock            |
| GET    | `/products/{id}/movements` | Retrieve stock movement history |

Example:

```http
POST /api/products/1/stock
Content-Type: application/json
```

```json
{
  "type": "in",
  "qty": 10,
  "note": "Inventory restock"
}
```

Supported movement types:

- `in`: Increase stock.
- `out`: Decrease stock.

### Orders

| Method | Endpoint              | Description            |
| ------ | --------------------- | ---------------------- |
| POST   | `/orders`             | Create an order        |
| GET    | `/orders/{id}`        | Retrieve order details |
| POST   | `/orders/{id}/cancel` | Cancel an order        |

Create an order:

```http
POST /api/orders
Content-Type: application/json
```

```json
{
  "customer": "John Doe",
  "items": [
    {
      "sku": "SKU-001",
      "qty": 2
    },
    {
      "sku": "SKU-002",
      "qty": 1
    }
  ]
}
```

Product prices and order totals are calculated on the backend using database records. The frontend cannot determine or override transaction prices.

## Error Handling

The API uses HTTP status codes to communicate request results.

| Status Code | Description                              |
| ----------- | ---------------------------------------- |
| 200         | Request successful                       |
| 201         | Resource created                         |
| 204         | Request successful with no response body |
| 400         | Invalid request                          |
| 404         | Resource not found                       |
| 409         | Data conflict or insufficient stock      |
| 500         | Internal server error                    |

Example insufficient stock response:

```json
{
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "sku": "SKU-001",
    "available": 5
  }
}
```

The frontend uses the error response to display meaningful feedback to users.

## Database Design

StockFlow uses four primary database tables:

| Table               | Description                                  |
| ------------------- | -------------------------------------------- |
| `products`          | Stores product information and current stock |
| `stock_movements`   | Records inventory changes                    |
| `sales_orders`      | Stores sales order information               |
| `sales_order_items` | Stores individual products within an order   |

Stock movements provide an inventory change history, while sales orders and their items represent sales transactions.

## Engineering Decisions

### Transactional Order Creation

Order creation uses database transactions to ensure that order records, order items, stock movements, and stock deductions are committed atomically.

If any operation fails, the transaction is rolled back to prevent partial updates.

### Concurrent Stock Protection

The order repository uses row-level locking through `SELECT ... FOR UPDATE`, acquiring product locks in a consistent SKU order.

This approach prevents concurrent orders from overselling the same inventory.

### Server-Side Price Calculation

Product prices are retrieved directly from the database. Client-submitted prices are not trusted for order calculations.

### Centralized API Client

The frontend uses a centralized API client to handle HTTP requests, response parsing, and API error handling.

### Separation of Concerns

The backend separates handlers, services, repositories, models, and configuration to keep responsibilities organized and maintainable.

## Automated Testing

### Backend Tests

Backend tests must use a dedicated test database, not the development database.

From the `backend` directory, configure the test database connection in Windows PowerShell:

```powershell
$env:CGO_ENABLED = "1"
$env:STOCKFLOW_TEST_DATABASE_URL = "postgres://stockflow:YOUR_PASSWORD@localhost:5432/stockflow_test?sslmode=disable"
```

Replace `YOUR_PASSWORD` with the password configured for your local PostgreSQL instance.

Make sure the `stockflow_test` database exists and its schema has been initialized before running the tests.

Run all backend tests:

```bash
go test ./...
```

Run tests with the Go race detector:

```bash
go test -race -v ./...
```

The order repository tests cover:

- Successful order creation.
- Insufficient stock with no partial database changes.
- Concurrent order creation and stock protection.

### Frontend Tests

From the `frontend` directory, run:

```bash
npm run test
```

Run the production build:

```bash
npm run build
```

## Docker Troubleshooting

Run these commands from the project root.

**Check running containers:**

```bash
docker compose --env-file ./backend/.env ps
```

**Inspect PostgreSQL logs:**

```bash
docker compose --env-file ./backend/.env logs -f postgres
```

**Restart the PostgreSQL service:**

```bash
docker compose --env-file ./backend/.env restart postgres
```

**Stop the services:**

```bash
docker compose --env-file ./backend/.env down
```

The `-v` option is intentionally not included in the normal shutdown command because it removes associated volumes and may delete database data.

## Future Improvements

Potential future enhancements include:

- Authentication and role-based access control.
- Order history and order listing.
- Daily and monthly sales reports.
- Idempotency keys to prevent duplicate transactions.
- More advanced pagination and filtering.
- Additional automated integration tests.
- CI/CD pipeline.
- Monitoring and structured logging.

## Author

StockFlow was developed as a full-stack technical assessment project to demonstrate application development using Go, PostgreSQL, React, and TypeScript.
