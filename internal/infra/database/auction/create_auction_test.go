package auction

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/sunnygosdk/auctiongoexpert/internal/entity/auction_entity"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func setupTestDB(t *testing.T, dbName string) (*mongo.Database, func()) {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI("mongodb://admin:admin@localhost:27017/?authSource=admin"))

	if err != nil {
		t.Skip("MongoDB não disponível para teste")
	}
	cleanup := func() {
		client.Database(dbName).Drop(context.Background())
		client.Disconnect(context.Background())
	}
	return client.Database(dbName), cleanup
}

func setupRepo(t *testing.T, dbName string) *AuctionRepository {
	os.Setenv("AUCTION_INTERVAL", "3s")
	os.Setenv("AUCTION_CHECK_INTERVAL", "1s")

	db, cleanup := setupTestDB(t, dbName)
	t.Cleanup(cleanup)

	repo := NewAuctionRepository(db)
	t.Cleanup(repo.Stop)

	return repo
}

func createTestAuction(t *testing.T, repo *AuctionRepository, name string) *auction_entity.Auction {
	auction, err := auction_entity.CreateAuction(
		name,
		"Electronics",
		"Integration test product",
		auction_entity.New,
	)
	if err != nil {
		t.Fatalf("Failed to create auction entity: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := repo.CreateAuction(ctx, auction); err != nil {
		t.Fatalf("Failed to insert auction: %v", err)
	}
	return auction
}

func TestAuctionAutoClose(t *testing.T) {
	repo := setupRepo(t, "test_auction_auto_close")
	auction := createTestAuction(t, repo, "Test Product")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	created, err := repo.FindAuctionById(ctx, auction.Id)
	if err != nil {
		t.Fatalf("Failed to find auction: %v", err)
	}
	if created.Status != auction_entity.Active {
		t.Errorf("Expected Active auction, got %v", created.Status)
	}

	time.Sleep(5 * time.Second)

	updated, err := repo.FindAuctionById(ctx, auction.Id)
	if err != nil {
		t.Fatalf("Failed to find auction after auto-close: %v", err)
	}
	if updated.Status != auction_entity.Completed {
		t.Errorf("Expected Completed auction after auto-close, got %v", updated.Status)
	}
}

func TestAuctionStop(t *testing.T) {
	repo := setupRepo(t, "test_auction_stop")
	repo.Stop()
}

func TestGetDuration(t *testing.T) {
	os.Unsetenv("AUCTION_INTERVAL")
	d := getDuration("AUCTION_INTERVAL", 5*time.Minute)
	if d != 5*time.Minute {
		t.Errorf("Expected fallback 5m, got %v", d)
	}

	os.Setenv("AUCTION_INTERVAL", "2m")
	d2 := getDuration("AUCTION_INTERVAL", 5*time.Minute)
	if d2 != 2*time.Minute {
		t.Errorf("Expected 2m, got %v", d2)
	}
}

func TestAutoCloseMultipleAuctions(t *testing.T) {
	repo := setupRepo(t, "test_multi_auctions")
	names := []string{"A", "B", "C"}

	for _, n := range names {
		createTestAuction(t, repo, "Product "+n)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	time.Sleep(5 * time.Second)

	active, _ := repo.FindActiveAuctions(ctx)
	if len(active) != 0 {
		t.Errorf("Expected 0 active auctions, got %d", len(active))
	}
}
