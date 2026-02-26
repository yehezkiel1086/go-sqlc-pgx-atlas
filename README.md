# Go Job Board API

Modern Job Board API built in Go with a zero-ORM, type-safe PostgreSQL stack (pgx + sqlc + Atlas). Designed with clean architecture and production best practices.

## Overview

This project demonstrates how to build a production-ready REST API in Go with a strong focus on database correctness, performance, and maintainability.

Instead of relying on traditional ORMs, this API uses:

- **pgx** for high-performance PostgreSQL access and connection pooling
- **sqlc** for compile-time type-safe SQL query generation
- **Atlas** for versioned, declarative schema migrations
- A lightweight **DBTX interface** to support transaction-safe execution

The goal of this project is to showcase a modern backend architecture that prioritizes:

- Explicit SQL over ORM abstractions
- Transactional integrity
- Compile-time safety
- Clear separation of concerns
- Production-oriented database design

## Key Features

- Role-based users (job seeker / company admin)
- Company and job management
- Filterable & paginated job listings
- Transaction-safe job applications
- Composite uniqueness constraints to prevent duplicate applications
- Soft deletes & optimistic locking
- Clean layered architecture (handler → service → repository → database)

## Why Zero ORM?

While ORMs improve developer speed in small projects, they often introduce:
- Hidden queries
- Performance unpredictability
- Weak control over transactions
- Runtime errors instead of compile-time failures

This project demonstrates how to maintain full control over SQL while still benefiting from type safety and developer ergonomics.

## Architecture Philosophy

This repository follows a clean, production-oriented structure:

- Explicit SQL stored in version-controlled files
- Query code generated at build time
- Transaction-safe database interactions
- Clear separation between transport, business logic, and persistence layers

The result is a backend that is predictable, testable, and ready to scale.

![Job listings ERD](/assets/Job%20listings.png)
