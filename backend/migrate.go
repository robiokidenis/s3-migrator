package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
	"crypto/md5"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func performMigration(req MigrationRequest) (*MigrationResponse, error) {
	ctx := context.Background()
	
	// Configure source S3 client
	sourceRegion := req.SourceRegion
	if sourceRegion == "" {
		sourceRegion = "us-east-1"
	}

	sourceEndpoint := req.SourceEndpoint
	if !strings.HasPrefix(sourceEndpoint, "http://") && !strings.HasPrefix(sourceEndpoint, "https://") {
		sourceEndpoint = "https://" + sourceEndpoint
	}

	sourceResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               sourceEndpoint,
			SigningRegion:     sourceRegion,
			HostnameImmutable: true,
		}, nil
	})

	sourceCfg := aws.Config{
		Region:                      sourceRegion,
		Credentials:                 credentials.NewStaticCredentialsProvider(req.SourceAccessKeyID, req.SourceSecretAccessKey, ""),
		EndpointResolverWithOptions: sourceResolver,
	}

	sourceClient := s3.NewFromConfig(sourceCfg, func(o *s3.Options) {
		o.UsePathStyle = !strings.Contains(sourceEndpoint, "amazonaws.com")
	})

	// Configure destination S3 client
	destRegion := req.DestRegion
	if destRegion == "" {
		destRegion = "us-east-1"
	}

	destEndpoint := req.DestEndpoint
	if !strings.HasPrefix(destEndpoint, "http://") && !strings.HasPrefix(destEndpoint, "https://") {
		destEndpoint = "https://" + destEndpoint
	}

	destResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               destEndpoint,
			SigningRegion:     destRegion,
			HostnameImmutable: true,
		}, nil
	})

	destCfg := aws.Config{
		Region:                      destRegion,
		Credentials:                 credentials.NewStaticCredentialsProvider(req.DestAccessKeyID, req.DestSecretAccessKey, ""),
		EndpointResolverWithOptions: destResolver,
	}

	destClient := s3.NewFromConfig(destCfg, func(o *s3.Options) {
		o.UsePathStyle = !strings.Contains(destEndpoint, "amazonaws.com")
	})

	objects, err := listAllObjects(ctx, sourceClient, req.SourceBucket)
	if err != nil {
		return nil, fmt.Errorf("failed to list objects: %w", err)
	}

	response := &MigrationResponse{
		TotalFiles:      len(objects),
		SuccessfulFiles: 0,
		FailedFiles:     0,
		Errors:          []ErrorDetail{},
	}

	log.Printf("Starting migration of %d objects from %s to %s", len(objects), req.SourceBucket, req.DestBucket)

	for _, obj := range objects {
		if obj.Key == nil {
			continue
		}

		err := copyObjectBetweenClients(ctx, sourceClient, destClient, req.SourceBucket, req.DestBucket, *obj.Key)
		if err != nil {
			response.FailedFiles++
			response.Errors = append(response.Errors, ErrorDetail{
				ObjectKey: *obj.Key,
				Error:     err.Error(),
			})
			log.Printf("Failed to copy %s: %v", *obj.Key, err)
		} else {
			response.SuccessfulFiles++
			log.Printf("Successfully copied: %s", *obj.Key)
		}
	}

	response.Message = fmt.Sprintf("Migration completed: %d successful, %d failed out of %d total files",
		response.SuccessfulFiles, response.FailedFiles, response.TotalFiles)

	return response, nil
}

func listAllObjects(ctx context.Context, client *s3.Client, bucket string) ([]types.Object, error) {
	var objects []types.Object
	var continuationToken *string

	for {
		input := &s3.ListObjectsV2Input{
			Bucket:            aws.String(bucket),
			ContinuationToken: continuationToken,
		}

		result, err := client.ListObjectsV2(ctx, input)
		if err != nil {
			return nil, err
		}

		objects = append(objects, result.Contents...)

		if !aws.ToBool(result.IsTruncated) {
			break
		}
		continuationToken = result.NextContinuationToken
	}

	return objects, nil
}

func copyObjectBetweenClients(ctx context.Context, sourceClient, destClient *s3.Client, sourceBucket, destBucket, key string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	headOutput, err := sourceClient.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(sourceBucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to get object metadata: %w", err)
	}

	getOutput, err := sourceClient.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(sourceBucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to get object: %w", err)
	}
	defer getOutput.Body.Close()

	putInput := &s3.PutObjectInput{
		Bucket:      aws.String(destBucket),
		Key:         aws.String(key),
		Body:        getOutput.Body,
		ContentType: headOutput.ContentType,
	}

	if headOutput.ContentLength != nil {
		putInput.ContentLength = headOutput.ContentLength
	}

	if headOutput.Metadata != nil {
		putInput.Metadata = headOutput.Metadata
	}

	_, err = destClient.PutObject(ctx, putInput)
	if err != nil {
		return fmt.Errorf("failed to put object: %w", err)
	}

	return nil
}

func listBucketContents(req ListBucketRequest) (*FileNode, error) {
	ctx := context.Background()
	
	region := req.Region
	if region == "" {
		region = "us-east-1"
	}

	endpoint := req.Endpoint
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		endpoint = "https://" + endpoint
	}

	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               endpoint,
			SigningRegion:     region,
			HostnameImmutable: true,
		}, nil
	})

	cfg := aws.Config{
		Region:                      region,
		Credentials:                 credentials.NewStaticCredentialsProvider(req.AccessKeyID, req.SecretAccessKey, ""),
		EndpointResolverWithOptions: customResolver,
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = !strings.Contains(endpoint, "amazonaws.com")
	})

	objects, err := listAllObjects(ctx, client, req.BucketName)
	if err != nil {
		return nil, err
	}

	root := &FileNode{
		Name:     req.BucketName,
		Path:     "/",
		IsFolder: true,
		Children: []FileNode{},
	}

	fileMap := make(map[string]*FileNode)
	fileMap["/"] = root

	for _, obj := range objects {
		if obj.Key == nil {
			continue
		}

		parts := strings.Split(*obj.Key, "/")
		currentPath := ""
		parent := root

		for i, part := range parts {
			if i == 0 {
				currentPath = part
			} else {
				currentPath = currentPath + "/" + part
			}

			isFolder := i < len(parts)-1

			if _, exists := fileMap[currentPath]; !exists {
				node := &FileNode{
					Name:     part,
					Path:     currentPath,
					IsFolder: isFolder,
					Children: []FileNode{},
				}

				if !isFolder {
					if obj.Size != nil {
						node.Size = *obj.Size
					}
					if obj.LastModified != nil {
						node.Modified = obj.LastModified.Format(time.RFC3339)
					}
				}

				parent.Children = append(parent.Children, *node)
				fileMap[currentPath] = &parent.Children[len(parent.Children)-1]
			}

			if i < len(parts)-1 {
				parent = fileMap[currentPath]
			}
		}
	}

	sortChildren(root)
	return root, nil
}

func sortChildren(node *FileNode) {
	if len(node.Children) == 0 {
		return
	}

	sort.Slice(node.Children, func(i, j int) bool {
		if node.Children[i].IsFolder != node.Children[j].IsFolder {
			return node.Children[i].IsFolder
		}
		return node.Children[i].Name < node.Children[j].Name
	})

	for i := range node.Children {
		if node.Children[i].IsFolder {
			sortChildren(&node.Children[i])
		}
	}
}

func startMigrationJob(req StartMigrationRequest) (*MigrationJob, error) {
	jobID := generateJobID(req.MigrationRequest)
	
	// If resuming, check if job exists
	if req.ResumeJobID != "" {
		jobsMutex.RLock()
		existingJob, exists := migrationJobs[req.ResumeJobID]
		jobsMutex.RUnlock()
		
		if exists {
			existingJob.Status = "running"
			existingJob.UpdatedAt = time.Now()
			go resumeMigrationJob(existingJob)
			return existingJob, nil
		}
	}

	ctx := context.Background()
	
	// Configure source S3 client
	sourceRegion := req.SourceRegion
	if sourceRegion == "" {
		sourceRegion = "us-east-1"
	}

	sourceEndpoint := req.SourceEndpoint
	if !strings.HasPrefix(sourceEndpoint, "http://") && !strings.HasPrefix(sourceEndpoint, "https://") {
		sourceEndpoint = "https://" + sourceEndpoint
	}

	sourceResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               sourceEndpoint,
			SigningRegion:     sourceRegion,
			HostnameImmutable: true,
		}, nil
	})

	sourceCfg := aws.Config{
		Region:                      sourceRegion,
		Credentials:                 credentials.NewStaticCredentialsProvider(req.SourceAccessKeyID, req.SourceSecretAccessKey, ""),
		EndpointResolverWithOptions: sourceResolver,
	}

	sourceClient := s3.NewFromConfig(sourceCfg, func(o *s3.Options) {
		o.UsePathStyle = !strings.Contains(sourceEndpoint, "amazonaws.com")
	})

	// Get list of all objects
	objects, err := listAllObjects(ctx, sourceClient, req.SourceBucket)
	if err != nil {
		return nil, fmt.Errorf("failed to list objects: %w", err)
	}

	// Create job with file statuses
	fileStatuses := make(map[string]FileStatus)
	for _, obj := range objects {
		if obj.Key != nil {
			fileStatuses[*obj.Key] = FileStatus{
				Status:    "pending",
				Size:      *obj.Size,
				UpdatedAt: time.Now(),
			}
		}
	}

	job := &MigrationJob{
		ID:             jobID,
		Status:         "running",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		SourceConfig:   req.MigrationRequest,
		TotalFiles:     len(objects),
		CompletedFiles: 0,
		FailedFiles:    0,
		FileStatuses:   fileStatuses,
		Errors:         []ErrorDetail{},
		ProgressPercent: 0,
	}

	jobsMutex.Lock()
	migrationJobs[jobID] = job
	jobsMutex.Unlock()

	// Start migration in background
	go performMigrationJob(job)

	return job, nil
}

func generateJobID(req MigrationRequest) string {
	data := fmt.Sprintf("%s_%s_%s_%d", req.SourceBucket, req.DestBucket, req.SourceEndpoint, time.Now().Unix())
	hash := md5.Sum([]byte(data))
	return fmt.Sprintf("job_%x", hash[:8])
}

func performMigrationJob(job *MigrationJob) {
	ctx := context.Background()
	req := job.SourceConfig
	
	// Configure source S3 client
	sourceRegion := req.SourceRegion
	if sourceRegion == "" {
		sourceRegion = "us-east-1"
	}

	sourceEndpoint := req.SourceEndpoint
	if !strings.HasPrefix(sourceEndpoint, "http://") && !strings.HasPrefix(sourceEndpoint, "https://") {
		sourceEndpoint = "https://" + sourceEndpoint
	}

	sourceResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               sourceEndpoint,
			SigningRegion:     sourceRegion,
			HostnameImmutable: true,
		}, nil
	})

	sourceCfg := aws.Config{
		Region:                      sourceRegion,
		Credentials:                 credentials.NewStaticCredentialsProvider(req.SourceAccessKeyID, req.SourceSecretAccessKey, ""),
		EndpointResolverWithOptions: sourceResolver,
	}

	sourceClient := s3.NewFromConfig(sourceCfg, func(o *s3.Options) {
		o.UsePathStyle = !strings.Contains(sourceEndpoint, "amazonaws.com")
	})

	// Configure destination S3 client
	destRegion := req.DestRegion
	if destRegion == "" {
		destRegion = "us-east-1"
	}

	destEndpoint := req.DestEndpoint
	if !strings.HasPrefix(destEndpoint, "http://") && !strings.HasPrefix(destEndpoint, "https://") {
		destEndpoint = "https://" + destEndpoint
	}

	destResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               destEndpoint,
			SigningRegion:     destRegion,
			HostnameImmutable: true,
		}, nil
	})

	destCfg := aws.Config{
		Region:                      destRegion,
		Credentials:                 credentials.NewStaticCredentialsProvider(req.DestAccessKeyID, req.DestSecretAccessKey, ""),
		EndpointResolverWithOptions: destResolver,
	}

	destClient := s3.NewFromConfig(destCfg, func(o *s3.Options) {
		o.UsePathStyle = !strings.Contains(destEndpoint, "amazonaws.com")
	})

	log.Printf("Starting migration job %s: %d objects from %s to %s", job.ID, job.TotalFiles, req.SourceBucket, req.DestBucket)

	// Process each file
	for key, fileStatus := range job.FileStatuses {
		// Check if job is paused
		jobsMutex.RLock()
		if job.Status == "paused" {
			jobsMutex.RUnlock()
			log.Printf("Job %s paused", job.ID)
			return
		}
		jobsMutex.RUnlock()

		// Skip already completed files
		if fileStatus.Status == "completed" {
			continue
		}

		// Update status to migrating
		jobsMutex.Lock()
		fileStatus.Status = "migrating"
		fileStatus.UpdatedAt = time.Now()
		job.FileStatuses[key] = fileStatus
		jobsMutex.Unlock()

		// Perform the copy
		err := copyObjectBetweenClients(ctx, sourceClient, destClient, req.SourceBucket, req.DestBucket, key)
		
		jobsMutex.Lock()
		if err != nil {
			fileStatus.Status = "failed"
			fileStatus.Error = err.Error()
			job.FailedFiles++
			job.Errors = append(job.Errors, ErrorDetail{
				ObjectKey: key,
				Error:     err.Error(),
			})
			log.Printf("Job %s: Failed to copy %s: %v", job.ID, key, err)
		} else {
			fileStatus.Status = "completed"
			job.CompletedFiles++
			log.Printf("Job %s: Successfully copied: %s", job.ID, key)
		}
		
		fileStatus.UpdatedAt = time.Now()
		job.FileStatuses[key] = fileStatus
		job.ProgressPercent = float64(job.CompletedFiles+job.FailedFiles) / float64(job.TotalFiles) * 100
		job.UpdatedAt = time.Now()
		jobsMutex.Unlock()
	}

	// Mark job as completed
	jobsMutex.Lock()
	job.Status = "completed"
	job.UpdatedAt = time.Now()
	jobsMutex.Unlock()

	log.Printf("Migration job %s completed: %d successful, %d failed out of %d total files", 
		job.ID, job.CompletedFiles, job.FailedFiles, job.TotalFiles)
}

func resumeMigrationJob(job *MigrationJob) {
	log.Printf("Resuming migration job %s", job.ID)
	performMigrationJob(job)
}

func testBucketConnection(req TestBucketRequest) TestBucketResponse {
	ctx := context.Background()
	
	region := req.Region
	if region == "" {
		region = "us-east-1"
	}

	endpoint := req.Endpoint
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		endpoint = "https://" + endpoint
	}

	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               endpoint,
			SigningRegion:     region,
			HostnameImmutable: true,
		}, nil
	})

	cfg := aws.Config{
		Region:                      region,
		Credentials:                 credentials.NewStaticCredentialsProvider(req.AccessKeyID, req.SecretAccessKey, ""),
		EndpointResolverWithOptions: customResolver,
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = !strings.Contains(endpoint, "amazonaws.com")
	})

	response := TestBucketResponse{
		BucketName: req.BucketName,
		CanRead:    false,
		CanWrite:   false,
		Success:    false,
		ObjectCount: 0,
	}

	// Test read permissions
	_, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket:  aws.String(req.BucketName),
		MaxKeys: aws.Int32(1), // Just test with 1 object to check permissions
	})

	if err != nil {
		response.Message = fmt.Sprintf("Failed to connect: %v", err)
		return response
	}

	response.CanRead = true

	// Get total object count for the bucket
	objects, err := listAllObjects(ctx, client, req.BucketName)
	if err == nil {
		response.ObjectCount = len(objects)
	}

	// Test write permissions by attempting to create a test object
	testKey := ".s3-migrator-test-" + fmt.Sprintf("%d", time.Now().Unix())
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(req.BucketName),
		Key:    aws.String(testKey),
		Body:   strings.NewReader("test"),
	})

	if err == nil {
		response.CanWrite = true
		
		// Clean up the test object
		_, _ = client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(req.BucketName),
			Key:    aws.String(testKey),
		})
	}

	response.Success = true
	
	if response.CanRead && response.CanWrite {
		response.Message = fmt.Sprintf("✓ Connected successfully - %d objects, read/write access", response.ObjectCount)
	} else if response.CanRead {
		response.Message = fmt.Sprintf("⚠ Connected with read-only access - %d objects", response.ObjectCount)
	} else {
		response.Message = "⚠ Connected but no read access"
	}

	return response
}