# dune-api

Simple REST API built with Go, Gin, GORM, PostgreSQL, and JWT auth.

I wrote this myself while learning Go backend basics (handlers, middleware, bcrypt password hashing, JWT tokens, and Postgres queries). This is not vibe coded.

## Endpoints

Public:
- `POST /agents/register` - register an agent (`codename`, `house`, `password`)
- `POST /agents/login` - login and get a JWT token

Protected (`Authorization: Bearer <token>`):
- `GET /agents/me` - get current logged-in agent info
- `POST /spice` - create a spice log
- `GET /spice` - list spice logs belonging to the logged-in agent
- `DELETE /spice/:id` - delete your own spice log

## Running locally

Create a `.env` file in the root folder:

```env
PORT=8080
DSN=host=localhost user=postgres password=yourpassword dbname=dune port=5432 sslmode=disable
JWT_SECRET=your-secret-key
```

Then run:

```bash
go run main.go
```

There is also a `requests.http` file for testing all the routes with VS Code REST Client.
