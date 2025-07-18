# DjangoBackend/Dockerfile
FROM python:3.11-slim

WORKDIR /app

# Copy requirements.txt from myproj subfolder
COPY myproj/requirements.txt /app/
RUN pip install --no-cache-dir -r requirements.txt

# Copy entire DjangoBackend content
COPY . /app/

# Run from the directory where manage.py is located
CMD ["python", "manage.py", "runserver", "0.0.0.0:8000"]