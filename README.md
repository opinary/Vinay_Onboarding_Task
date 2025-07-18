Polling App (Django + Go)
A simple polling application using Django (backend) and a Go client that fetches and displays poll data from the Django API via internal networking in Docker.

📦 Project Structure
bash
Copy
Edit
.
├── django/            # Django app (API provider)
│   ├── polls/         # Polls app
│   └── manage.py
│
├── go-client/         # Go client (API consumer)
│   ├── main.go
│   ├── handler/
│   └── service/
│
├── docker-compose.yml
├── .env               # Shared config (e.g., internal token, base URLs)
└── README.md
🚀 Getting Started
Prerequisites
Docker

Docker Compose

🔧 Setup & Run
Clone the repository:

bash
Copy
Edit
git clone https://github.com/your-username/your-repo.git
cd your-repo
Create a .env file in the root directory:

env
Copy
Edit
INTERNAL_API_TOKEN=super-secret-shared-token-123456
DJANGO_BASE_URL=http://django:8000
Build and run the services:

bash
Copy
Edit
docker compose up --build
Access:

Django app (admin panel & API): http://localhost:8000

Go client: http://localhost:8081/poll

🔐 Internal Token Auth
The Go client authenticates with the Django backend using a shared internal API token passed via the X-Internal-Token header.

Make sure the token matches in:

.env (used by both Django and Go)

Django middleware or mixins

Go client (pollService)

🧪 API Testing
You can test the Django API manually:

bash
Copy
Edit
curl -H "X-Internal-Token: super-secret-shared-token-123456" http://localhost:8000/polls/?format=json
⚙️ Tech Stack
Backend: Django (Python)

Client: Go + Gin framework

Containerization: Docker, Docker Compose

🐳 Docker Tips
Free up ports 8000 and 8081 if you get address already in use.

Rebuild from scratch:

bash
Copy
Edit
docker compose down --volumes
docker compose up --build
🧾 License
MIT — free to use and modify.