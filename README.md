# Go Backend Microservice

Production-ready backend microservice built with Go.

## Features

- REST API with Gin
- Clean Architecture
- MySQL integration
- Dockerized environment
- Layered structure (handler / service / repository)

## Run with Docker

```bash
docker-compose up --build

API Endpoints

GET /users
GET /users/:id
POST /users
PUT /users/:id
DELETE /users/:id