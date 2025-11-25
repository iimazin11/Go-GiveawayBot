package giveaway

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"time"

	"gobot/db"
	"gobot/models"

	"github.com/bwmarrin/discordgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var StartCommand = &discordgo.ApplicationCommand{
	Name:        "gstart",
	Description: "Start a new giveaway",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Name:        "prize",
			Description: "The prize for the giveaway",
			Type:        discordgo.ApplicationCommandOptionString,
			Required:    true,
		},
		{
			Name:        "winners",
			Description: "Number of winners",
			Type:        discordgo.ApplicationCommandOptionInteger,
			Required:    true,
			MinValue:    &minValue,
		},
		{
			Name:        "duration",
			Description: "Duration (e.g., 1s, 30m, 2h, 1d)",
			Type:        discordgo.ApplicationCommandOptionString,
			Required:    true,
		},
	},
}

var minValue = float64(1)

func parseDuration(durationStr string, startTime time.Time) (time.Time, error) {
	re := regexp.MustCompile(`^(\d+)([smhd])$`)
	matches := re.FindStringSubmatch(durationStr)
	if len(matches) != 3 {
		return time.Time{}, fmt.Errorf("invalid duration format")
	}

	value, _ := strconv.Atoi(matches[1])
	unit := matches[2]

	switch unit {
	case "s":
		return startTime.Add(time.Duration(value) * time.Second), nil
	case "m":
		return startTime.Add(time.Duration(value) * time.Minute), nil
	case "h":
		return startTime.Add(time.Duration(value) * time.Hour), nil
	case "d":
		return startTime.Add(time.Duration(value) * 24 * time.Hour), nil
	default:
		return time.Time{}, fmt.Errorf("invalid unit")
	}
}

func StartHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Member.Permissions&discordgo.PermissionManageGuild == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ You need the Manage Server (MANAGE_GUILD) permission to use this command.",
			},
		})
		return
	}

	options := i.ApplicationCommandData().Options

	var prize string
	var winners int64
	var durationStr string

	for _, opt := range options {
		switch opt.Name {
		case "prize":
			prize = opt.StringValue()
		case "winners":
			winners = opt.IntValue()
		case "duration":
			durationStr = opt.StringValue()
		}
	}

	startTime := time.Now()
	endTime, err := parseDuration(durationStr, startTime)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Invalid duration format! Use: 1s, 30m, 2h, 1d",
			},
		})
		return
	}

	giveaway := models.Giveaway{
		Prize:           prize,
		Winners:         int(winners),
		StartTime:       startTime,
		EndTime:         endTime,
		Participants:    []string{},
		Status:          "active",
		SelectedWinners: []string{},
		CreatedBy:       i.Member.User.ID,
		GuildID:         i.GuildID,
		ChannelID:       i.ChannelID,
	}

	collection := db.DB.Collection("giveaways")
	result, err := collection.InsertOne(context.Background(), giveaway)
	if err != nil {
		log.Printf("Error creating giveaway: %v", err)
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Failed to create giveaway!",
			},
		})
		return
	}

	objID := result.InsertedID.(primitive.ObjectID).Hex()

	embed := &discordgo.MessageEmbed{
		Title:       prize,
		Description: fmt.Sprintf("Ends: <t:%d:R> (<t:%d:f>)\nHosted by: <@%s>\n**Winners:** %d\n**Entries:** 0", endTime.Unix(), endTime.Unix(), i.Member.User.ID, winners),
		Color:       0x5865F2,
		Footer: &discordgo.MessageEmbedFooter{
			Text: fmt.Sprintf("Giveaway ended"),
		},
	}

	msg, err := s.ChannelMessageSendComplex(i.ChannelID, &discordgo.MessageSend{
		Embeds: []*discordgo.MessageEmbed{embed},
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.Button{
						Label:    "",
						Emoji:    &discordgo.ComponentEmoji{Name: "🎉"},
						Style:    discordgo.PrimaryButton,
						CustomID: "giveaway_join_" + objID,
					},
				},
			},
		},
	})
	if err != nil {
		log.Printf("Error sending giveaway message: %v", err)
		return
	}

	collection.UpdateOne(context.Background(),
		bson.M{"_id": result.InsertedID},
		bson.M{"$set": bson.M{
			"messageId":  msg.ID,
			"giveawayId": msg.ID,
		}},
	)

	wait := time.Until(endTime)
	go func(messageID string, chID string, objID string, wait time.Duration) {
		if wait > 0 {
			time.Sleep(wait)
		}
		_ = AutoEndGiveaway(s, objID, chID, messageID)
	}(msg.ID, i.ChannelID, objID, wait)

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ Giveaway started successfully!",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
