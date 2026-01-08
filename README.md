# Irrigation Analytics Service 🚜 💧

A high-performance REST API designed to analyze irrigation efficiency, water usage, and year-over-year trends for large-scale agricultural operations.

## 🏗 Architecture

The solution implements a **Clean Architecture** pattern to ensure separation of concerns and scalability.

- **Infrastructure:**
  - **Nginx (Reverse Proxy):** Handles TLS termination (HTTPS) and forwards traffic to the application.
  - **Go (Backend):** Core application logic using **Gin** (Web Framework) and **GORM** (ORM).
  - **PostgreSQL:** Primary datastore optimized for time-series queries.

- **Data Flow:**
  `Client (HTTPS)` -> `Nginx (Offloads SSL)` -> `Go Service (HTTP :8080)` -> `PostgreSQL`

## 🚀 Getting Started

### Prerequisites
- Docker & Docker Compose
- OpenSSL (to generate dev certificates)

### 1. Generate SSL Certificates (Local Dev)
Since Nginx handles TLS termination, we need self-signed certificates for local development.

```bash
mkdir -p deploy/certs
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout deploy/certs/server.key -out deploy/certs/server.crt \
  -subj "/C=US/ST=State/L=City/O=AgriTech/CN=localhost"

```

### 2. Run the Application

Use Docker Compose to build and start the entire stack.

```bash
docker-compose up --build

```

*Note: The application will automatically seed the database with ~2,000 records spanning 3 years if the database is empty.*

---

## 📡 API Reference

**Base URL:** `https://localhost:8443`

### Get Irrigation Analytics

Returns aggregated metrics and time-series data for a specific farm.

`GET /v1/farms/{farm_id}/irrigation/analytics`

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `start_date` | string | No | Format `YYYY-MM-DD`. Defaults to last 30 days. |
| `end_date` | string | No | Format `YYYY-MM-DD`. |
| `sector_id` | int | No | Filter by specific sector. |
| `aggregation` | string | No | Grouping: `daily` (default), `weekly`, `monthly`. |

#### Example Request

```bash
# Use -k to ignore self-signed certificate warning in dev
curl -k "https://localhost:8443/v1/farms/1/irrigation/analytics?aggregation=daily"

```

#### Example Response

```json
{
  "farm_id": 1,
  "metrics": {
    "total_irrigation_volume_mm": 450.5,
    "average_efficiency": 0.85,
    "same_period_-1": { ... }, 
    "period_comparison": {
      "volume_change_percent": 7.2
    }
  },
  "time_series": [ ... ]
}

```

---

## 🧠 Design Decisions & Optimizations

### 1. Database Optimization (Performance)

The `irrigation_data` table is expected to grow to millions of rows. To mitigate latency:

* **Composite Indexes:** I created `idx_farm_time` (`farm_id`, `start_time`) and `idx_sector_time`.
* *Reasoning:* Most queries filter by Farm AND a Date Range. A composite index allows the database to jump directly to the relevant block of data without scanning the whole table.


* **Database-Level Aggregation:**
* *Strategy:* Instead of fetching raw rows to Go, I use SQL aggregations (`SUM`, `AVG`, `DATE_TRUNC`).
* *Benefit:* Drastically reduces network I/O and memory usage in the Go service.


### 2. Year-over-Year (YoY) Strategy

* **Parallel Processing:** The requirements ask for current period, previous year (-1), and 2 years ago (-2).
* **Logic:** The service calculates the date ranges for `-1 year` and `-2 years` and executes optimized queries for those specific windows.

### 3. Security

* **TLS Termination:** SSL is handled by Nginx. The Go application resides in a private Docker network and is not directly exposed to the internet, reducing the attack surface.

---

## 📚 API Documentation

The API specification is fully documented using the **OpenAPI 3.0** standard. This ensures that the API contract is clear for frontend developers and external integrators.

### Viewing the Documentation
The raw OpenAPI definition file is located in this repository at:
`docs/openapi.yaml`

To visualize and interact with the API documentation:
1. Copy the content of `docs/openapi.yaml`.
2. Go to [Swagger Editor](https://editor.swagger.io/).
3. Paste the content into the editor.

### Key Endpoints
* `GET /v1/farms/{farm_id}/irrigation/analytics`: Returns aggregated irrigation metrics, efficiency calculations, and year-over-year comparisons (Current vs -1 Year vs -2 Years).

---

