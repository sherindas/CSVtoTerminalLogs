package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
)

type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Message   string `json:"message"`
	Level     string `json:"level"`
}

func main() {
	r := gin.Default()

	// Enable CORS for Angular frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Upload endpoint
	r.POST("/api/upload", handleUpload)
	
	// Generate logs endpoint
	r.POST("/api/generate-logs", handleGenerateLogs)
	
	// Download endpoint
	r.GET("/api/download/:filename", handleDownload)

	fmt.Println("Server starting on :8080")
	r.Run(":8080")
}

func handleUpload(c *gin.Context) {
	file, header, err := c.Request.FormFile("csvfile")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}
	defer file.Close()

	// Create uploads directory if it doesn't exist
	os.MkdirAll("uploads", 0755)
	
	// Save uploaded file
	filename := filepath.Join("uploads", header.Filename)
	out, err := os.Create(filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save file"})
		return
	}
	defer out.Close()
	
	_, err = io.Copy(out, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "File uploaded successfully",
		"filename": header.Filename,
	})
}

func handleGenerateLogs(c *gin.Context) {
	var request struct {
		Filename string `json:"filename"`
		Format   string `json:"format"` // "txt" or "pdf"
	}
	
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Process CSV and generate logs
	logs, err := processCSVFile(filepath.Join("uploads", request.Filename))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Generate output file
	outputFilename, err := generateLogFile(logs, request.Format)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Logs generated successfully",
		"download_url":   fmt.Sprintf("/api/download/%s", outputFilename),
		"output_file":    outputFilename,
	})
}

func handleDownload(c *gin.Context) {
	filename := c.Param("filename")
	filepath := filepath.Join("output", filename)
	
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}
	
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.File(filepath)
}

// TODO: Replace this with your actual CSV processing function
func processCSVFile(filename string) ([]LogEntry, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var logs []LogEntry
	
	// Example processing - replace with your actual logic
	for i, record := range records {
		if i == 0 {
			continue // Skip header
		}
		
		log := LogEntry{
			Timestamp: time.Now().Format("2006-01-02 15:04:05"),
			Message:   fmt.Sprintf("Processing row %d: %v", i, record),
			Level:     "INFO",
		}
		logs = append(logs, log)
		
		// Simulate some processing
		fmt.Printf("Processing CSV row %d: %v\n", i, record)
	}
	
	return logs, nil
}

func generateLogFile(logs []LogEntry, format string) (string, error) {
	os.MkdirAll("output", 0755)
	
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("logs_%s.%s", timestamp, format)
	filepath := filepath.Join("output", filename)
	
	if format == "txt" {
		file, err := os.Create(filepath)
		if err != nil {
			return "", err
		}
		defer file.Close()
		
		for _, logEntry := range logs {
			fmt.Fprintf(file, "[%s] %s: %s\n", logEntry.Timestamp, logEntry.Level, logEntry.Message)
		}
	} else if format == "pdf" {
		pdf := gofpdf.New("P", "mm", "A4", "")
		pdf.AddPage()
		pdf.SetFont("Arial", "B", 16)
		
		// Title
		pdf.Cell(40, 10, "CSV Processing Log Report")
		pdf.Ln(12)
		
		pdf.SetFont("Arial", "", 12)
		pdf.Cell(40, 10, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04:05")))
		pdf.Ln(15)
		
		// Log entries
		pdf.SetFont("Arial", "", 10)
		for _, logEntry := range logs {
			logText := fmt.Sprintf("[%s] %s: %s", logEntry.Timestamp, logEntry.Level, logEntry.Message)
			
			// Handle long text by splitting into multiple lines
			if len(logText) > 80 {
				// Split long lines
				for len(logText) > 80 {
					pdf.Cell(0, 6, logText[:80])
					pdf.Ln(6)
					logText = "    " + logText[80:] // Indent continuation
				}
				if len(logText) > 0 {
					pdf.Cell(0, 6, logText)
					pdf.Ln(6)
				}
			} else {
				pdf.Cell(0, 6, logText)
				pdf.Ln(6)
			}
		}
		
		err := pdf.OutputFileAndClose(filepath)
		if err != nil {
			return "", err
		}
	}
	
	return filename, nil
}