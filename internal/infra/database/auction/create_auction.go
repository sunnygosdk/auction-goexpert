package auction

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sunnygosdk/auctiongoexpert/configuration/logger"
	"github.com/sunnygosdk/auctiongoexpert/internal/entity/auction_entity"
	"github.com/sunnygosdk/auctiongoexpert/internal/internal_error"

	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}
type AuctionRepository struct {
	Collection    *mongo.Collection
	interval      time.Duration
	checkInterval time.Duration
	cancel        context.CancelFunc
}

func NewAuctionRepository(db *mongo.Database) *AuctionRepository {
	ctx, cancel := context.WithCancel(context.Background())

	repo := &AuctionRepository{
		Collection:    db.Collection("auctions"),
		interval:      getDuration("AUCTION_INTERVAL", 5*time.Minute),
		checkInterval: getDuration("AUCTION_CHECK_INTERVAL", 30*time.Second),
		cancel:        cancel,
	}

	go repo.startMonitoring(ctx)

	return repo
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {
	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}
	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	return nil
}

func (ar *AuctionRepository) startMonitoring(ctx context.Context) {
	ticker := time.NewTicker(ar.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("Auction monitoring stopped")
			return
		case <-ticker.C:
			ar.closeExpired(ctx)
		}
	}
}

func (ar *AuctionRepository) closeExpired(ctx context.Context) {
	active, err := ar.FindActiveAuctions(ctx)
	if err != nil {
		logger.Error("Error fetching active auctions", err)
		return
	}

	now := time.Now()
	for _, a := range active {
		endTime := a.Timestamp.Add(ar.interval)
		if now.After(endTime) {
			if err := ar.UpdateAuctionStatus(ctx, a.Id, auction_entity.Completed); err != nil {
				logger.Error("Error closing auction", err)
				continue
			}
			logger.Info(fmt.Sprintf("Auction %s closed automatically", a.Id))
		}
	}
}

func (ar *AuctionRepository) Stop() {
	if ar.cancel != nil {
		ar.cancel()
	}
}

func getDuration(env string, fallback time.Duration) time.Duration {
	if val := os.Getenv(env); val != "" {
		if d, err := time.ParseDuration(val); err == nil {
			return d
		}
	}
	return fallback
}
