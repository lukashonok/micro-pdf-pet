package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lukashonok/micro-pdf-pet/internal/mq"
	"github.com/lukashonok/micro-pdf-pet/internal/mq/messages"
	"github.com/lukashonok/micro-pdf-pet/internal/storage"
	amqp "github.com/rabbitmq/amqp091-go"
)

func MqRecreatePdf(services mq.DefaultServices) func(amqp.Delivery) {
	fmt.Println("In MqRecreatePdf")
	return func(msg amqp.Delivery) {
		fmt.Println("In amqp.Delivery", string(msg.Body))
		// Parse message body into Book
		var book messages.MqBookMsg
		if err := json.Unmarshal(msg.Body, &book); err != nil {
			log.Printf("failed to unmarshal book: %v", err)
			return
		}

		log.Printf("[MqRecreatePdf] received book: ID=%s, Title=%s, Author=%s",
			book.ID, book.Title, book.Author)

		// 1) generate PDF
		buf, err := services.Pdf.GeneratePDF(book.Title, book.Author)
		if err != nil {
			log.Printf("failed to generate pdf: %v", err)
			return
		}

		// 2) upload PDF to Minio
		objectName := fmt.Sprintf("%s.pdf", book.ID)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := services.Minio.EnsureBucket(ctx); err != nil {
			log.Printf("failed to ensure bucket: %v", err)
			return
		}
		if err := services.Minio.UploadBytes(ctx, objectName, buf.Bytes()); err != nil {
			log.Printf("failed to upload pdf: %v", err)
			return
		}

		url, err := services.Minio.PresignedURL(ctx, objectName, 24*time.Hour)
		if err != nil {
			log.Printf("failed to create presigned url: %v", err)
			return
		}

		// 3) publish event back to RabbitMQ
		eventObj := messages.MqPdfGeneratedMsg{
			Event:     "pdf.generated",
			BookID:    book.ID,
			ObjectKey: objectName,
			URL:       url,
			Timestamp: time.Now().UTC(),
		}

		if err := services.PdfPublisher.Publish("pdf.generated", eventObj); err != nil {
			log.Printf("warning: failed to publish pdf.generated: %v", err)
		}

		log.Printf("✅ PDF generated for book %s and uploaded as %s", book.ID, objectName)
	}
}

func MqDeletePdf(services mq.DefaultServices) func(amqp.Delivery) {
	return func(msg amqp.Delivery) {
		// Parse message body into Book
		var book messages.MqBookMsg
		if err := json.Unmarshal(msg.Body, &book); err != nil {
			log.Printf("failed to unmarshal book: %v", err)
			return
		}

		log.Printf("[MqDeletePdf] received book: ID=%s, Title=%s", book.ID, book.Title)

		// 1) delete PDF from Minio
		objectName := fmt.Sprintf("%s.pdf", book.ID)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := services.Minio.DeleteObject(ctx, objectName); err != nil {
			log.Printf("failed to delete pdf: %v", err)
			return
		}

		// 2) publish event back to RabbitMQ
		event := map[string]string{
			"event":      "pdf.deleted",
			"book_id":    book.ID,
			"object_key": objectName,
			"timestamp":  time.Now().UTC().Format(time.RFC3339),
		}
		body, _ := json.Marshal(event)

		if err := services.PdfPublisher.Publish("pdf.deleted", body); err != nil {
			log.Printf("warning: failed to publish pdf.deleted: %v", err)
		}

		log.Printf("🗑️ PDF deleted for book %s (%s)", book.ID, objectName)
	}
}

func GetAccess(c *gin.Context, minio *storage.MinioClient) {

}
