# 🛒 E-Commerce Microservices Project (Go + Kafka + JWT)

## 📌 Overview

This project is a **mini E-Commerce system** built using **Go (Golang), PostgreSQL, Kafka, and JWT Authentication**.
It is designed to demonstrate **real-world backend architecture concepts** including:

* Microservices architecture
* JWT-based authentication & authorization
* Asynchronous communication using Kafka
* Order lifecycle management
* Event-driven processing

---

## 🎯 Objective

The main goal of this project is to **gain hands-on experience with:**

* Secure authentication using JWT
* Designing scalable microservices
* Implementing Kafka producers & consumers
* Handling real-world order workflows
* Building clean and modular Go applications

---

## 🏗️ Architecture

```
Client (Postman / UI)
        ↓
   User Service (JWT Auth)
        ↓
   Order Service (Business Logic)
        ↓
   Kafka (orders topic)
        ↓
   Warehouse Service (Consumer)
        ↓
   PostgreSQL Database
```

---

## ⚙️ Microservices

### 1️⃣ User Service

Handles authentication and user management.

**Features:**

* User Signup
* User Login
* JWT Token Generation
* Protected Routes

---

### 2️⃣ Order Service

Handles product browsing, cart, and order placement.

**Features:**

* View Products
* Add to Cart
* Place Order
* Fake Payment (COD)
* Kafka Producer (sends order events)

---

### 3️⃣ Warehouse Service

Handles order fulfillment asynchronously.

**Features:**

* Kafka Consumer
* Updates Order Status → `DISPATCHED`

---

## 🔄 Order Flow

1. User signs up / logs in
2. JWT token is issued
3. User browses products
4. Adds items to cart
5. Proceeds to checkout
6. Selects **Cash on Delivery (COD)**
7. Order is placed → status = `CONFIRMED`
8. Order event is sent to Kafka
9. Warehouse service consumes event
10. Order status updated → `DISPATCHED`

---

## 🔐 Authentication Flow (JWT)

```
Login → Generate JWT Token
      ↓
Client stores token
      ↓
Each request includes:
Authorization: Bearer <token>
      ↓
Middleware validates token
      ↓
Access granted / denied
```

---

## 📦 Tech Stack

| Component   | Technology   |
| ----------- | ------------ |
| Backend     | Go (Golang)  |
| Database    | PostgreSQL   |
| Messaging   | Apache Kafka |
| Auth        | JWT          |
| API Testing | Postman      |

---

## 🗂️ Project Structure

```
ecommerce/
│
├── user-service/
│   ├── main.go
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│
├── order-service/
│   ├── main.go
│   ├── handlers/
│   ├── kafka/
│   ├── models/
│
├── warehouse-service/
│   ├── main.go
│   ├── consumer/
│
├── common/
│   ├── db.go
│   ├── jwt.go
│
└── README.md
```

---

## 📊 Order Status Lifecycle

```
CREATED → CONFIRMED → DISPATCHED
```

---

## 🚀 How to Run (High Level)

1. Start PostgreSQL
2. Start Kafka & Zookeeper
3. Run services individually:

   * user-service
   * order-service
   * warehouse-service
4. Use Postman to test APIs

---

## 🧪 Sample APIs

### User Service

* `POST /signup`
* `POST /login`

### Order Service

* `GET /products`
* `POST /cart/add`
* `POST /order/place`

---

## ⚠️ Important Notes

* JWT token is required for all protected routes
* Kafka is used for async communication (Order → Warehouse)
* Payment is simulated (COD only)
* This is a learning-focused project, not production-ready

---

## 📚 Learning Outcomes

By completing this project, you will understand:

* How JWT authentication works internally
* How microservices communicate
* Kafka producer & consumer flow
* Event-driven system design
* Backend structuring in Go

---

## 🔥 Future Enhancements

* Add real payment gateway integration
* Introduce API Gateway
* Add Redis for caching
* Dockerize all services
* Implement retries & dead-letter queues (DLQ)

---

## 👨‍💻 Author

Saketh Malapati - Go Dev
Built as a hands-on learning project for mastering backend systems with Go, Kafka, and JWT.


