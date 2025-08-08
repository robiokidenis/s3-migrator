package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

type MigrationRequest struct {
	SourceEndpoint        string `json:"sourceEndpoint"`
	SourceAccessKeyID     string `json:"sourceAccessKeyId"`
	SourceSecretAccessKey string `json:"sourceSecretAccessKey"`
	SourceBucket          string `json:"sourceBucket"`
	SourceRegion          string `json:"sourceRegion"`
	
	DestEndpoint        string `json:"destEndpoint"`
	DestAccessKeyID     string `json:"destAccessKeyId"`
	DestSecretAccessKey string `json:"destSecretAccessKey"`
	DestBucket          string `json:"destBucket"`
	DestRegion          string `json:"destRegion"`
}

type MigrationResponse struct {
	TotalFiles      int           `json:"totalFiles"`
	SuccessfulFiles int           `json:"successfulFiles"`
	FailedFiles     int           `json:"failedFiles"`
	Errors          []ErrorDetail `json:"errors"`
	Message         string        `json:"message"`
}

type ErrorDetail struct {
	ObjectKey string `json:"objectKey"`
	Error     string `json:"error"`
}

type ListBucketRequest struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	BucketName      string `json:"bucketName"`
	Region          string `json:"region"`
}

type FileNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	Size     int64      `json:"size"`
	IsFolder bool       `json:"isFolder"`
	Children []FileNode `json:"children,omitempty"`
	Modified string     `json:"modified"`
}

type MigrationJob struct {
	ID                string               `json:"id"`
	Status            string               `json:"status"` // "running", "paused", "completed", "failed"
	CreatedAt         time.Time            `json:"createdAt"`
	UpdatedAt         time.Time            `json:"updatedAt"`
	SourceConfig      MigrationRequest     `json:"sourceConfig"`
	TotalFiles        int                  `json:"totalFiles"`
	CompletedFiles    int                  `json:"completedFiles"`
	FailedFiles       int                  `json:"failedFiles"`
	FileStatuses      map[string]FileStatus `json:"fileStatuses"`
	Errors            []ErrorDetail        `json:"errors"`
	ProgressPercent   float64              `json:"progressPercent"`
}

type FileStatus struct {
	Status    string    `json:"status"` // "pending", "migrating", "completed", "failed"
	Size      int64     `json:"size"`
	UpdatedAt time.Time `json:"updatedAt"`
	Error     string    `json:"error,omitempty"`
}

type StartMigrationRequest struct {
	MigrationRequest
	ResumeJobID string `json:"resumeJobId,omitempty"`
}

type MigrationStatusResponse struct {
	Job      *MigrationJob `json:"job"`
	Message  string        `json:"message"`
}

type TestBucketRequest struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	BucketName      string `json:"bucketName"`
	Region          string `json:"region"`
}

type TestBucketResponse struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	BucketName  string `json:"bucketName"`
	ObjectCount int    `json:"objectCount"`
	CanRead     bool   `json:"canRead"`
	CanWrite    bool   `json:"canWrite"`
}

var (
	migrationJobs = make(map[string]*MigrationJob)
	jobsMutex     sync.RWMutex
)

func main() {
	r := mux.NewRouter()
	
	r.HandleFunc("/migrate", handleStartMigration).Methods("POST", "OPTIONS")
	r.HandleFunc("/migration/{jobId}/status", handleMigrationStatus).Methods("GET", "OPTIONS")
	r.HandleFunc("/migration/{jobId}/pause", handlePauseMigration).Methods("POST", "OPTIONS")
	r.HandleFunc("/migration/{jobId}/resume", handleResumeMigration).Methods("POST", "OPTIONS")
	r.HandleFunc("/migrations", handleListMigrations).Methods("GET", "OPTIONS")
	r.HandleFunc("/list-bucket", handleListBucket).Methods("POST", "OPTIONS")
	r.HandleFunc("/test-bucket", handleTestBucket).Methods("POST", "OPTIONS")
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
	}).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)
	
	log.Println("Server starting on port 8080...")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal("Error starting server:", err)
	}
}

func handleStartMigration(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	var req StartMigrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.SourceEndpoint == "" || req.SourceAccessKeyID == "" || req.SourceSecretAccessKey == "" ||
		req.SourceBucket == "" || req.DestEndpoint == "" || req.DestAccessKeyID == "" || 
		req.DestSecretAccessKey == "" || req.DestBucket == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	job, err := startMigrationJob(req)
	if err != nil {
		log.Printf("Migration start error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := MigrationStatusResponse{
		Job:     job,
		Message: "Migration job started",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func handleMigrationStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	vars := mux.Vars(r)
	jobID := vars["jobId"]

	jobsMutex.RLock()
	job, exists := migrationJobs[jobID]
	jobsMutex.RUnlock()

	if !exists {
		http.Error(w, "Migration job not found", http.StatusNotFound)
		return
	}

	response := MigrationStatusResponse{
		Job:     job,
		Message: "Migration status retrieved",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func handlePauseMigration(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	vars := mux.Vars(r)
	jobID := vars["jobId"]

	jobsMutex.Lock()
	job, exists := migrationJobs[jobID]
	if exists && job.Status == "running" {
		job.Status = "paused"
		job.UpdatedAt = time.Now()
	}
	jobsMutex.Unlock()

	if !exists {
		http.Error(w, "Migration job not found", http.StatusNotFound)
		return
	}

	response := MigrationStatusResponse{
		Job:     job,
		Message: "Migration paused",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func handleResumeMigration(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	vars := mux.Vars(r)
	jobID := vars["jobId"]

	jobsMutex.Lock()
	job, exists := migrationJobs[jobID]
	if exists && job.Status == "paused" {
		job.Status = "running"
		job.UpdatedAt = time.Now()
		go resumeMigrationJob(job)
	}
	jobsMutex.Unlock()

	if !exists {
		http.Error(w, "Migration job not found", http.StatusNotFound)
		return
	}

	response := MigrationStatusResponse{
		Job:     job,
		Message: "Migration resumed",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func handleListMigrations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	jobsMutex.RLock()
	jobs := make([]*MigrationJob, 0, len(migrationJobs))
	for _, job := range migrationJobs {
		jobs = append(jobs, job)
	}
	jobsMutex.RUnlock()

	if err := json.NewEncoder(w).Encode(jobs); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func handleListBucket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	var req ListBucketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Endpoint == "" || req.AccessKeyID == "" || req.SecretAccessKey == "" || req.BucketName == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	files, err := listBucketContents(req)
	if err != nil {
		log.Printf("List bucket error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(files); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func handleTestBucket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	var req TestBucketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Endpoint == "" || req.AccessKeyID == "" || req.SecretAccessKey == "" || req.BucketName == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	response := testBucketConnection(req)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}