# Screenshots

## Setup

Registering the Docker Postgres server in pgAdmin:

![pgAdmin register server](./00-setup/pgadmin-register-server.jpg)

## Users & API Key Auth

POST `/v1/users`, GET `/v1/users` without key (401), and GET `/v1/users` with key (200):

![Users API test](./01-users-auth/users-post-get-auth.jpg)

`users` table in pgAdmin showing generated `api_key` values:

![pgAdmin users table](./01-users-auth/pgadmin-users-table.jpg)
