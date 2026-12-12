package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

func main() {
	if len(os.Args) < 2 {
		help()
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "bucket":
		if len(os.Args) < 3 {
			fmt.Println("Missing bucket command. Try: cli bucket list")
			help()
			os.Exit(1)
		}
		arguments := os.Args[2]
		switch arguments {
		case "list":
			listBucket()
		case "create":
			if len(os.Args) < 5 {
				fmt.Println("Missing bucket name or visibility. Try: cli bucket create <name> <public/private>")
				help()
				os.Exit(1)
			}
			bucketName := os.Args[3]
			visibility := os.Args[4]
			createBucket(bucketName, visibility)
		default:
			fmt.Printf("Unknown bucket command: %s\n\n", arguments)
			help()
			os.Exit(0)
		}
	case "help":
		help()
	case "version":
		version()
	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		help()
		os.Exit(0)
	}
}

func help() {
	fmt.Println("Usage: cli <command>")
	fmt.Println("Commands:")
	fmt.Println("  bucket     Does bucket operations")
	fmt.Println("  help       Show this help message")
	fmt.Println("  version    Show the version of the CLI")
	fmt.Println("\nUsage: cli bucket <command>")
	fmt.Println("Bucket Commands:")
	fmt.Println("  list       List all the buckets")
}

func version() {
	fmt.Println("CLI version 1.0.0")
}

func listBucket() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file:", err)
		os.Exit(1)
	}
	sdkConfig, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(os.Getenv("AWS_REGION")))
	if err != nil {
		fmt.Printf("Unable to load AWS SDK config: %v\n", err)
		os.Exit(1)
	}
	s3Client := s3.NewFromConfig(sdkConfig, func(o *s3.Options) {
		o.UsePathStyle = true
	})
	list, err := s3Client.ListBuckets(context.TODO(), &s3.ListBucketsInput{BucketRegion: aws.String(os.Getenv("AWS_REGION"))})
	if err != nil {
		fmt.Printf("Unable to list buckets: %v\n", err)
	}
	fmt.Println("Buckets:")
	for _, bucket := range list.Buckets {
		fmt.Println(" -", *bucket.Name)
	}
	os.Exit(0)
}

func createBucket(name string, visibility string) {
	if visibility != "public" && visibility != "private" {
		fmt.Println("Invalid visibility. Use 'public' or 'private'.\n")
		help()
		os.Exit(1)
	}
	fmt.Println("Creating bucket:", name, "with visibility:", visibility)
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file:", err)
		os.Exit(1)
	}
	sdkConfig, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(os.Getenv("AWS_REGION")))
	if err != nil {
		fmt.Printf("Unable to load AWS SDK config: %v\n", err)
		os.Exit(1)
	}
	s3Client := s3.NewFromConfig(sdkConfig,func(o *s3.Options) {
		o.UsePathStyle = true
	})
	switch visibility {
	case "public":
		_, err = s3Client.CreateBucket(context.TODO(), &s3.CreateBucketInput{
			Bucket: aws.String(name),
		})
	case "private":
		_, err = s3Client.CreateBucket(context.TODO(), &s3.CreateBucketInput{
			Bucket: aws.String(name),
		})
	default:
		fmt.Println("Invalid visibility. Use 'public' or 'private'.\n")
		help()
		os.Exit(1)
	}
	if err != nil {
		fmt.Printf("Unable to create bucket: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Bucket created successfully.")
	os.Exit(0)
}
