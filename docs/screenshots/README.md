# Screenshots

## Setup

Registering the Docker Postgres server in pgAdmin:

![pgAdmin register server](./00-setup/pgadmin-register-server.jpg)

## Users & API Key Auth

POST `/v1/users`, GET `/v1/users` without key (401), and GET `/v1/users` with key (200):

![Users API test](./01-users-auth/users-post-get-auth.jpg)

`users` table in pgAdmin showing generated `api_key` values:

![pgAdmin users table](./01-users-auth/pgadmin-users-table.jpg)

## Feeds

POST `/v1/feeds` (201), GET `/v1/feeds` (200), and duplicate URL (409):

![Feeds API test](./02-feeds/feeds-post-get-409.jpg)

`feeds` table in pgAdmin:

![pgAdmin feeds table](./02-feeds/pgadmin-feeds-table.jpg)

## Feed Follows

POST `/v1/feed_follows` (201) and GET `/v1/feed_follows` (200):

![Feed follows API test](./03-feed-follows/feed-follows-post-get.jpg)

`feed_follows` table in pgAdmin:

![pgAdmin feed_follows table](./03-feed-follows/pgadmin-feed-follows-table.jpg)

## Scraper & Posts

Background scraper logs and `GET /v1/posts`:

![Scraper logs and posts API](./04-posts/scraper-and-posts-api.jpg)

`posts` table in pgAdmin (24 scraped posts from Golang Weekly and HN Golang):

![pgAdmin posts table](./04-posts/pgadmin-posts-table.jpg)
