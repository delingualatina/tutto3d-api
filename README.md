# Tutto3D Go API (`api-tutto`)

REST API in Go for managing Tutto3D products backed by **Supabase PostgreSQL**, ready to deploy on **Render**.

## Endpoints

| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Public | Health check + DB ping |
| `POST` | `/api/auth/verify` | Admin Key | Verifies `ADMIN_API_KEY` |
| `GET` | `/api/products` | Public | List products (`?category=`, `?stockStatus=`, `?featured=`, `?search=`) |
| `GET` | `/api/products/{id}` | Public | Get product by `id` or `slug` |
| `POST` | `/api/products` | Admin Key | Create a product |
| `PUT` | `/api/products/{id}` | Admin Key | Update a product |
| `DELETE` | `/api/products/{id}` | Admin Key | Delete a product |

Admin endpoints accept either:
- `Authorization: Bearer <ADMIN_API_KEY>`
- `X-Admin-Key: <ADMIN_API_KEY>`

## Local Setup

1. Copy `.env.example` to `.env` and fill in `DATABASE_URL` (from Supabase -> **Project Settings -> Database -> Connection string -> URI**; use the **Transaction Pooler** URI for Render IPv4 compatibility) and `ADMIN_API_KEY`.
2. Seed existing products from `lumina3D/src/data/products.json`:
   ```bash
   go run ./cmd/seed
   ```
   (You can also run `migrations/001_init.sql` manually in the Supabase SQL Editor if you prefer.)
3. Start the API server:
   ```bash
   go run ./cmd/server
   ```

## Deploying on Render

1. Push `api-tutto` to a GitHub repository (or point Render's **Root Directory** to `api-tutto`).
2. Create a new **Web Service** on Render using **Docker** (or import `render.yaml`).
3. Set environment variables in Render:
   - `DATABASE_URL` — Supabase **Transaction Pooler** URI (`...:6543/postgres?sslmode=require`)
   - `ADMIN_API_KEY` — Strong secret used by the Admin panel
   - `ALLOWED_ORIGINS` — Comma-separated URLs of `lumina3D` and `admin` (e.g. `https://tutto3d.vercel.app,https://admin-tutto3d.vercel.app`)
   - `AUTO_MIGRATE` — `true`
4. Render automatically injects `PORT` and checks `/health`.
