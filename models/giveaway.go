package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Giveaway struct {
	ID              primitive.ObjectID `bson:"_id,omitempty"`
	Prize           string             `bson:"prize"`
	Winners         int                `bson:"winners"`
	StartTime       time.Time          `bson:"startTime"`
	EndTime         time.Time          `bson:"endTime"`
	Participants    []string           `bson:"participants"`
	Status          string             `bson:"status"`
	SelectedWinners []string           `bson:"selectedWinners"`
	CreatedBy       string             `bson:"createdBy"`
	GuildID         string             `bson:"guildId"`
	ChannelID       string             `bson:"channelId"`
	MessageID       string             `bson:"messageId"`
	GiveawayID      string             `bson:"giveawayId"`
}
