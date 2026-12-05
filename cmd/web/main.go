package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-playground/form"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/sumit-poudel/astral/internal/bucket"
	"github.com/sumit-poudel/astral/internal/db"
	"github.com/sumit-poudel/astral/views"
)

type application struct {
	logger         *slog.Logger
	queries        *db.Queries
	sessionManager *scs.SessionManager
	formDecoder    *form.Decoder
	bucket         bucket.BucketModelInterface
	template       *views.Tempalate
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	if err := godotenv.Load(); err != nil {
		logger.Warn(".env file not found")
	}

	dsn := os.Getenv("GOOSE_DBSTRING")

	pool, err := openDB(dsn)
	if err != nil {
		logger.Error("Unable to connect to database: ", slog.String("pg", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	sdkConfig, err := getSDKConfig()
	if err != nil {
		logger.Error("Unable to get AWS SDK client: ", slog.String("aws", err.Error()))
		os.Exit(1)
	}

	sessionManager := scs.New()
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Store = pgxstore.New(pool)

	app := &application{
		logger:         logger,
		queries:        db.New(pool),
		sessionManager: sessionManager,
		formDecoder:    form.NewDecoder(),
		bucket: &bucket.BucketModel{S3Client: s3.NewFromConfig(sdkConfig, func(o *s3.Options) {
			o.UsePathStyle = true
			o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
			o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
		})},
		template: views.NewTemplate(),
	}
	srv := &http.Server{
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		Handler:           app.router(),
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
		Addr:              ":8080",
	}
	logger.Info("Striting server at ", slog.String("port", ":8090"))
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("Error: ", slog.String("err", err.Error()))
		os.Exit(1)
	}
}

func openDB(dns string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.TODO(), dns)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, err
	}
	return pool, err
}

func getSDKConfig() (aws.Config, error) {
	sdkConfig, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(os.Getenv("AWS_REGION")))
	if err != nil {
		return sdkConfig, err
	}
	return sdkConfig, nil
}
