# ⚙️ micro-fiber-pet (Golang API)

🎥 **YouTube Guide:** [Watch the full setup here](https://youtube.com/your-guide-link)

---


## 🧠 Overview
**micro-pdf-pet** is a lightweight Golang microservice responsible for generating, saving, and providing access to PDF files.  
It integrates with **MinIO** for storage and **RabbitMQ** for event-driven updates.

This service is stateless — all files and data are stored externally.

## ⚙️ Core Features
- 🧾 Generates PDF files and uploads them to **MinIO**
- 🔗 Returns presigned URLs for secure access
- 📨 Publishes `pdf.ACTION` events to **RabbitMQ**
- 🚫 Does not store any data locally (completely stateless)

## 🧱 Architecture
- Runs as **two stateless pods** in Kubernetes  
- Uses **MinIO** as a persistent file store  
- Relies on **RabbitMQ** for inter-service communication  

## 🚀 Local Development
```bash
go mod tidy
go run main.go
```

## Global Schema

![Architecture](schema/global-schema.jpg)

## Kubernetes Schema
![Architecture](schema/kubernetes-schema.jpg)

📘 **micro-ui-pet** [github.com/lukashonok/micro-ui-pet](https://github.com/lukashonok/micro-ui-pet)

⚙️ **micro-fiber-pet** [github.com/lukashonok/micro-fiber-pet](https://github.com/lukashonok/micro-fiber-pet)

⚙️ **micro-pdf-pet** [github.com/lukashonok/micro-pdf-pet](https://github.com/lukashonok/micro-pdf-pet)

⚙️ **Shared Configs:** [github.com/lukashonok/micro-other-services-pet](https://github.com/lukashonok/micro-other-services-pet)