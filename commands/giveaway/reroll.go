package giveaway

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"gobot/db"

	"github.com/bwmarrin/discordgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var RerollCommand = &discordgo.ApplicationCommand{
	Name:        "greroll",
	Description: "Reroll winners for an ended giveaway",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Name:        "giveaway_id",
			Description: "The ID of the giveaway to reroll",
			Type:        discordgo.ApplicationCommandOptionString,
			Required:    true,
		},
	},
}

func RerollHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	giveawayID := options[0].StringValue()

	collection := db.DB.Collection("giveaways")

	var giveaway bson.M
	err := collection.FindOne(context.Background(), bson.M{"messageId": giveawayID}).Decode(&giveaway)
	if err != nil {
		objID, parseErr := primitive.ObjectIDFromHex(giveawayID)
		if parseErr == nil {
			err = collection.FindOne(context.Background(), bson.M{"_id": objID}).Decode(&giveaway)
		}
	}

	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Giveaway not found!",
			},
		})
		return
	}

	if i.Member.Permissions&discordgo.PermissionManageGuild == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ You need the Manage Server (MANAGE_GUILD) permission to use this command.",
			},
		})
		return
	}

	status, ok := giveaway["status"].(string)
	if !ok || status != "ended" {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ This giveaway has not ended yet!",
			},
		})
		return
	}

	var participants primitive.A
	if parts, ok := giveaway["participants"].(primitive.A); ok {
		participants = parts
	}

	var winners int64
	switch w := giveaway["winners"].(type) {
	case int32:
		winners = int64(w)
	case int64:
		winners = w
	case int:
		winners = int64(w)
	default:
		winners = 1
	}

	if len(participants) == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ No participants in this giveaway!",
			},
		})
		return
	}

	channelID, _ := giveaway["channelId"].(string)
	messageID, _ := giveaway["messageId"].(string)

	userIDs := make([]string, 0)
	if parts, ok := giveaway["participants"].(primitive.A); ok {
		for _, p := range parts {
			if idStr, ok := p.(string); ok {
				userIDs = append(userIDs, idStr)
			}
		}
	} else if parts2, ok := giveaway["participants"].([]interface{}); ok {
		for _, p := range parts2 {
			if idStr, ok := p.(string); ok {
				userIDs = append(userIDs, idStr)
			}
		}
	}

	if len(userIDs) == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: "❌ No participants to reroll."},
		})
		return
	}

	if int(winners) > len(userIDs) {
		winners = int64(len(userIDs))
	}

	rand.Seed(time.Now().UnixNano())
	perm := rand.Perm(len(userIDs))
	selected := make([]string, 0, winners)
	for idx := 0; idx < int(winners); idx++ {
		selected = append(selected, userIDs[perm[idx]])
	}

	objID := giveaway["_id"]
	selInterface := make([]interface{}, len(selected))
	for i, v := range selected {
		selInterface[i] = v
	}
	collection.UpdateOne(context.Background(), bson.M{"_id": objID}, bson.M{"$set": bson.M{"selectedWinners": selInterface}})

	winnersText := ""
	for idx, id := range selected {
		if idx > 0 {
			winnersText += ", "
		}
		winnersText += "<@" + id + ">"
	}

	userID := i.Member.User.ID
	rerollerMention := "<@" + userID + ">"

	messageLink := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", i.GuildID, channelID, messageID)

	rerollMsg := fmt.Sprintf("%s rerolled the giveaway! Congratulations %s! [↗](%s)", rerollerMention, winnersText, messageLink)

	msgRef := &discordgo.MessageReference{
		MessageID: messageID,
		ChannelID: channelID,
		GuildID:   i.GuildID,
	}

	s.ChannelMessageSendReply(channelID, rerollMsg, msgRef)

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ Winners have been rerolled!",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
