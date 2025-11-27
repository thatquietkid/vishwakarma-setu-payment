# Vishwakarma Setu - Payment Service 💰

A dedicated microservice responsible for **secure financial transactions** in the Vishwakarma Setu marketplace.  
It manages the **Escrow-based payment lifecycle** for machine sales and rentals.

> **Note:**  
> This service uses a **Mock Payment Gateway Strategy Pattern**, simulating providers like Razorpay for full end-to-end testing **without a real merchant account**.

---

## 📑 Table of Contents

- [Tech Stack](#-tech-stack)
- [Prerequisites](#-prerequisites)
- [Setup & Installation](#️-setup--installation)
  - [Clone Repository](#clone-the-repository)
  - [Install Dependencies](#install-dependencies)
  - [Environment Configuration](#environment-configuration)
  - [Run the Service](#run-the-service)
- [API Documentation](#-api-documentation--usage)
  - [1. Initiate Payment (Escrow Deposit)](#1-initiate-payment-escrow-deposit)
  - [2. Verify Payment Capture Funds](#2-verify-payment-capture-funds)
  - [3. Release Escrow Payout](#3-release-escrow-payout)
- [Running Tests](#-running-tests)

---

## 🚀 Tech Stack

- **Language:** Go (Golang)
- **Framework:** Echo v4
- **Database:** PostgreSQL (Shared instance)
- **ORM:** GORM

---

## 🛠️ Prerequisites

- Go **1.25.4**
- PostgreSQL
- (Optional) Docker & Docker Compose

---

## ⚙️ Setup & Installation

### Clone the Repository

```bash
git clone https://github.com/thatquietkid/vishwakarma-setu-payment.git
cd vishwakarma-setu-payment
```

### Install Dependencies

```bash
go mod tidy
```

### Environment Configuration

Create a `.env` file in the root directory:

```env
PORT=1327

# Use the same credentials as the main backend
DATABASE_DSN="host=localhost user=vishwakarma_user password=password dbname=vishwakarma_payment_db port=5432 sslmode=disable"
```

### Run the Service

```bash
go run main.go
```

Server starts at: [http://localhost:1327](http://localhost:1327)


---

## 📚 API Documentation & Usage

The service exposes endpoints to **Initiate**, **Verify**, and **Release** payments.

---

## 1. Initiate Payment (Escrow Deposit)

**Goal:**
Create a payment order (Mock Razorpay `/orders` API simulation).

**Endpoint:**
`POST /api/payments/initiate`

**Use Case:**
Buyer clicks **Pay Now** for a machine or rental.

### Request:

```bash
curl -X POST http://localhost:1327/api/payments/initiate \
  -H "Content-Type: application/json" \
  -d '{
    "reference_id": "machine-uuid-1234",
    "reference_type": "sale",
    "amount": 500000
  }'
```

### Response:

```json
{
  "order_id": "order_abc12345",
  "amount": 500000,
  "currency": "INR",
  "key_id": "rzp_test_mock_key"
}
```

> Copy `order_id` for the next step.

---

## 2. Verify Payment (Capture Funds)

**Goal:**
Confirm payment success & place the amount into **Escrow**.

**Endpoint:**
`POST /api/payments/verify`

**Mock Behavior:**

* Send `"signature": "fail"` → simulate **failed payment**
* Send any other string → **success**

### Request:

```bash
curl -X POST http://localhost:1327/api/payments/verify \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "order_abc12345",
    "payment_id": "pay_xyz98765",
    "signature": "any_valid_string_except_fail"
  }'
```

### Response (Success):

```json
{
  "status": "success",
  "message": "Payment verified and held in escrow"
}
```

> Funds are now *held safely* but **not yet transferred** to the seller.

---

## 3. Release Escrow (Payout)

**Goal:**
Transfer funds to the seller after buyer confirmation or rental return.

**Endpoint:**
`POST /api/payments/release`

### Request:

```bash
curl -X POST http://localhost:1327/api/payments/release \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "order_abc12345",
    "seller_account_id": "acct_seller_001"
  }'
```

### Response:

```json
{
  "status": "released",
  "amount_transferred": "475000.00"
}
```

> A **5% platform commission** is automatically deducted.
> (₹5,00,000 * 0.95 = ₹4,75,000)

---

## 🧪 Running Tests

### With `make` (requires gotestsum):

```bash
make test
```

### Standard Go Test:

```bash
go test ./controllers/...
```