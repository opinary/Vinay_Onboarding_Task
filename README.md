## Polling App – Django + Go + Docker

This is a simple polling app.

* **Backend:** Django (with token-protected API)
* **Client:** Go (Gin web framework)
* **Dockerized:** Ready to run with Docker Compose

- - -

### Project Structure

```
.
├── backend/               # Django project and app
│   ├── my            # Django settings and URLs
│   ├── polls/             # Django app (models, views, templates)
│   ├── manage.py
│   └── Dockerfile         # Django service Dockerfile
├── GoBackend/             # Go microservice
│   ├── handler/           # HTTP handlers
│   ├── service/           # API service logic
│   ├── main.go
│   ├── .env               # Internal API token
│   └── Dockerfile         # Go service Dockerfile
├── docker-compose.yaml    # Docker orchestration
└── README.md              # This file
```

- - -

### Quick Start

> Make sure you have Docker + Docker Compose installed.

1. **Clone the repo**

``` bash
git clone https://github.com/VinayKambar/proj
cd proj
```

2. **Start the app**

``` bash
docker compose up --build
```

3. **Access the services**
    * Go Client (Frontend API): [http://localhost:8081/poll](http://localhost:8081/poll)
    * Django Backend(admin): [http://localhost:8000/admin](http://localhost:8000)
   * Django Backend(vote): [http://localhost:8000/polls/:id](http://localhost:8000)
- - -

### Internal Token

The Go client fetches data from Django using a shared secret.

* Defined in `.env` as:

``` env
INTERNAL_API_TOKEN=super-secret-shared-token-123456
```

* Django uses `RequireInternalTokenMixin` to protect the API.
* Go client sends it via the `X-Internal-Token` header.

- - -

### Stopping the app

``` bash
docker compose down
```

To wipe volumes and rebuild clean:

``` bash
docker compose down --volumes
docker compose up --build
```

- - -

### Environment Variables

Store your secrets and config in `.env` (auto-loaded by Docker):

``` env
INTERNAL_API_TOKEN=super-secret-shared-token-123456
DJANGO_ALLOWED_HOSTS=localhost,django
```

- - -

### API Test

Example: Fetch polls via Go client

``` bash
curl http://localhost:8081/poll
```

Or directly via Django:

``` bash
curl -H "X-Internal-Token: super-secret-shared-token-123456" http://localhost:8000/polls/?format=json
```

- - -

### Tech Stack

* **Backend:** Django, SQLite
* **Client:** Go (Gin)
* **Auth:** Internal Token (via header)
* **Containerized:** Docker + Compose