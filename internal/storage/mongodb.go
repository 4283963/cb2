package storage

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"drone-avoidance-gateway/internal/config"
	"drone-avoidance-gateway/internal/model"
)

type MongoClient struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
	alertColl  *mongo.Collection
	ctx        context.Context
}

func NewMongoClient(cfg *config.MongoDBConfig) (*MongoClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(cfg.URI)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("mongodb connect failed: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("mongodb ping failed: %w", err)
	}

	database := client.Database(cfg.Database)
	collection := database.Collection(cfg.Collection)
	alertColl := database.Collection("collision_alerts")

	_, err = collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "drone_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "timestamp", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "grid_key", Value: 1}},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create telemetry indexes failed: %w", err)
	}

	_, err = alertColl.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "drone_id_1", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "drone_id_2", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "timestamp", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create alert indexes failed: %w", err)
	}

	return &MongoClient{
		client:     client,
		database:   database,
		collection: collection,
		alertColl:  alertColl,
		ctx:        context.Background(),
	}, nil
}

func (m *MongoClient) InsertTelemetry(record *model.TelemetryRecord) error {
	_, err := m.collection.InsertOne(m.ctx, record)
	return err
}

func (m *MongoClient) InsertCollisionAlert(alert *model.CollisionAlert) error {
	_, err := m.alertColl.InsertOne(m.ctx, alert)
	return err
}

func (m *MongoClient) BulkInsertTelemetry(records []interface{}) error {
	if len(records) == 0 {
		return nil
	}
	_, err := m.collection.InsertMany(m.ctx, records)
	return err
}

func (m *MongoClient) GetDroneHistory(droneID string, limit int64) ([]model.TelemetryRecord, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(limit)

	cursor, err := m.collection.Find(m.ctx, bson.M{"drone_id": droneID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(m.ctx)

	var records []model.TelemetryRecord
	if err := cursor.All(m.ctx, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func (m *MongoClient) GetActiveAlerts() ([]model.CollisionAlert, error) {
	cursor, err := m.alertColl.Find(m.ctx, bson.M{"status": "active"})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(m.ctx)

	var alerts []model.CollisionAlert
	if err := cursor.All(m.ctx, &alerts); err != nil {
		return nil, err
	}
	return alerts, nil
}

func (m *MongoClient) UpdateAlertStatus(alertID string, status string) error {
	filter := bson.M{"_id": alertID}
	update := bson.M{"$set": bson.M{"status": status}}
	_, err := m.alertColl.UpdateOne(m.ctx, filter, update)
	return err
}

func (m *MongoClient) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}
