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
│   └── go.mod
│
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
│
├── .env.example
├── .gitignore
├── docker-compose.yml
└── README.md
```

## Prerequisites

Make sure the following tools are installed:

- Go
- Node.js and npm
- Docker Desktop
- Git

## Getting Started

### 1. Clone the Repository

```bash
git clone <repository-url>
cd stockflow
```

### 2. Start PostgreSQL

From the project root, run:

```bash
docker compose up -d
```

Check the container status:

```bash
docker compose ps
```

PostgreSQL should report a healthy status.

The default configuration exposes PostgreSQL on host port `5433`, mapped to container port `5432`.

### 3. Database Migrations and Seed Data

The project includes SQL initialization files:

- `001_create_tables.sql` — creates the database tables and indexes.
- `002_seed_data.sql` — inserts initial sample products and orders.

For a fresh PostgreSQL data volume, Docker automatically executes SQL files mounted into `/docker-entrypoint-initdb.d`.

**Note:** PostgreSQL only executes these initialization scripts when the data directory is first initialized. Existing volumes are not automatically migrated when new SQL files are added. Apply subsequent migrations explicitly using a controlled migration process.

### 4. Run the Backend

Open a terminal:

```bash
cd backend
go mod download
go run ./cmd/api
```

The backend API runs at:

```text
http://localhost:8080
```

Make sure the backend loads the root environment configuration correctly.

### 5. Run the Frontend

Open another terminal:

```bash
cd frontend
npm install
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

From the backend directory:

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

Backend tests must use a dedicated test database, not the development database.

Example Windows PowerShell configuration:

```powershell
$env:CGO_ENABLED=1
$env:STOCKFLOW_TEST_DATABASE_URL="postgres://stockflow:stockflow_dev_password@localhost:5433/stockflow_test?sslmode=disable"

go test -race -v ./...
```

Make sure the `stockflow_test` database exists and its schema has been initialized before running the tests.

### Frontend Tests

From the frontend directory:

```bash
npm run test
```

Run the production build:

```bash
npm run build
```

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
