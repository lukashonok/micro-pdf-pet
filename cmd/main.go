package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/lukashonok/micro-pdf-pet/handlers"
	mq "github.com/lukashonok/micro-pdf-pet/internal/mq"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/lukashonok/micro-pdf-pet/internal/pdf"
	"github.com/lukashonok/micro-pdf-pet/internal/storage"

	"github.com/gin-gonic/gin"
)

type GenerateRequest struct {
	BookID string `json:"book_id" binding:"required"`
	Title  string `json:"title" binding:"required"`
	Author string `json:"author" binding:"required"`
}

func main() {
	// Setup Gin
	r := gin.Default()

	// Build default services (pdf, minio, etc.)
	defaultServices, err := buildDefaultServices()
	if err != nil {
		log.Fatalf("services building failed: %v", err.Error())
	}

	// Setup default request for gettin access to files
	r.GET("/get-access", func(ctx *gin.Context) {
		handlers.GetAccess(ctx, defaultServices.Minio)
	})

	// Setup RabbitMQ Producers Consumers
	setupInfrastructure(defaultServices)

	// Start HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func buildDefaultServices() (mq.DefaultServices, error) {
	services := mq.DefaultServices{
		// PdfPublisher: pdfPublisher,
		// Minio:        minioClient,
		// Pdf:          pg,
		// RabbitMQ:     rabbitMQ,
	}

	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found")
	} else {
		log.Println("File .env found, using local environment variables")
	}

	// Read configuration from env
	minioEndpoint := os.Getenv("MINIO_ENDPOINT")
	minioEndpointPort := os.Getenv("MINIO_ENDPOINT_PORT")
	minioAccess := os.Getenv("MINIO_ACCESS_KEY")
	minioSecret := os.Getenv("MINIO_SECRET_KEY")
	minioBucket := os.Getenv("MINIO_BUCKET")
	rabbitURL := os.Getenv("RABBITMQ_URL")
	fontPath := os.Getenv("FONT_PATH")

	if minioEndpoint == "" || minioEndpointPort == "" || minioAccess == "" || minioSecret == "" || minioBucket == "" || rabbitURL == "" || fontPath == "" {
		log.Fatal("missing required environment variables (MINIO_*, RABBITMQ_URL, FONT_PATH)")
	}

	// Init RabbitMQ
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		return services, fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return services, fmt.Errorf("open channel: %w", err)
	}

	rabbitMQ := mq.RabbitMQ{
		Connection: conn,
		Channel:    ch,
	}
	services.RabbitMQ = rabbitMQ

	// Init MinIO client
	fmt.Println(minioEndpoint + ":" + minioEndpointPort)
	minioClient, err := storage.NewMinioClient(minioEndpoint+":"+minioEndpointPort, minioAccess, minioSecret, minioBucket)
	if err != nil {
		log.Fatalf("minio init error: %v", err)
		return services, err
	}
	services.Minio = minioClient

	// Init RabbitMQ publisher (connection is reused)
	pdfPublisher, err := mq.NewPublisher(rabbitMQ, "micro_exchange")
	if err != nil {
		log.Fatalf("rabbitmq init error: %v", err)
		return services, err
	}
	services.PdfPublisher = pdfPublisher

	// Init PDF generator
	pg := pdf.NewPDFGenerator(fontPath)
	services.Pdf = pg

	return services, nil
}

func setupInfrastructure(services mq.DefaultServices) {
	// Starting Consumers for actions
	bookConsumer, err := mq.NewConsumer(services.RabbitMQ, "micro_exchange", "book_queue_pdfapp",
		services,
		map[string]mq.MqHandler{
			"book.created": handlers.MqRecreatePdf,
			"book.updated": handlers.MqRecreatePdf,
			"book.deleted": handlers.MqDeletePdf,
		})
	if err != nil {
		log.Fatalf("rabbitmq new consumer error: %v", err)
	}
	bookConsumer.Start()
}
