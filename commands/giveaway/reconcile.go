package giveaway

import (
	"context"
	"log"
	"time"

	"gobot/db"

	"github.com/bwmarrin/discordgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ReconcileEndedGiveaways(s *discordgo.Session) {
	collection := db.DB.Collection("giveaways")

	now := time.Now()
	query := bson.M{
		"status":  "active",
		"endTime": bson.M{"$lte": primitive.NewDateTimeFromTime(now)},
	}

	opts := options.Find().SetNoCursorTimeout(true)
	cursor, err := collection.Find(context.Background(), query, opts)
	if err != nil {
		log.Printf("Error querying overdue giveaways: %v", err)
		return
	}
	defer cursor.Close(context.Background())

	var overdue []bson.M
	err = cursor.All(context.Background(), &overdue)
	if err != nil {
		log.Printf("Error decoding overdue giveaways: %v", err)
		return
	}

	for _, giveaway := range overdue {
		objID := giveaway["_id"].(primitive.ObjectID).Hex()
		channelID, _ := giveaway["channelId"].(string)
		messageID, _ := giveaway["messageId"].(string)

		err := AutoEndGiveaway(s, objID, channelID, messageID)
		if err != nil {
			log.Printf("Error auto-ending giveaway %s: %v", objID, err)
		}
	}

	if len(overdue) > 0 {
		log.Printf("Reconciled %d overdue giveaways", len(overdue))
	}
}
