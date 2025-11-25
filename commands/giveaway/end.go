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

var EndCommand = &discordgo.ApplicationCommand{
	Name:        "gend",
	Description: "End a giveaway and select winners",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Name:        "giveaway_id",
			Description: "The ID of the giveaway to end (message ID or DB _id)",
			Type:        discordgo.ApplicationCommandOptionString,
			Required:    true,
		},
	},
}

func EndHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Member.Permissions&discordgo.PermissionManageGuild == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: "❌ You need the Manage Server (MANAGE_GUILD) permission to use this command."},
		})
		return
	}

	options := i.ApplicationCommandData().Options
	giveawayID := options[0].StringValue()

	_, _, _, _, _, err := EndGiveawayByMessage(s, giveawayID)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: "❌ " + err.Error()},
		})
		return
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ Giveaway ended! Winners have been selected!",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func EndGiveawayByMessage(s *discordgo.Session, giveawayID string) (string, string, string, int, string, error) {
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
		return "", "", "", 0, "", fmt.Errorf("Giveaway not found!")
	}

	channelID, _ := giveaway["channelId"].(string)
	messageID, _ := giveaway["messageId"].(string)
	prize, _ := giveaway["prize"].(string)

	var partList primitive.A
	if parts, ok := giveaway["participants"].(primitive.A); ok {
		partList = parts
	} else if parts2, ok := giveaway["participants"].([]interface{}); ok {
		partList = primitive.A(parts2)
	}

	userIDs := make([]string, 0, len(partList))
	for _, it := range partList {
		switch v := it.(type) {
		case string:
			userIDs = append(userIDs, v)
		case interface{}:
			if sStr, ok := v.(string); ok {
				userIDs = append(userIDs, sStr)
			}
		}
	}

	participantsCount := len(userIDs)
	if participantsCount == 0 {
		obj := giveaway["_id"]
		collection.UpdateOne(context.Background(), bson.M{"_id": obj}, bson.M{"$set": bson.M{"status": "ended"}})
		embed := &discordgo.MessageEmbed{
			Title:       prize,
			Description: fmt.Sprintf("Ended: <t:%d:R> (<t:%d:f>)\nHosted by: <@%s>\n**Winners:** No participants\n**Entries:** 0", time.Now().Unix(), giveaway["createdBy"]),
			Color:       0x2F3136,
			Footer:      &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("Ended at: %s", time.Now().Format("02/01/2006 15:04"))},
		}
		embeds := []*discordgo.MessageEmbed{embed}
		components := []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.Button{
						Label:    "",
						Emoji:    &discordgo.ComponentEmoji{Name: "🎉"},
						Style:    discordgo.SecondaryButton,
						CustomID: "giveaway_ended_" + fmt.Sprint(obj),
						Disabled: true,
					},
				},
			},
		}
		if channelID != "" && messageID != "" {
			s.ChannelMessageEditComplex(&discordgo.MessageEdit{
				Channel:    channelID,
				ID:         messageID,
				Embeds:     &embeds,
				Components: &components,
			})
		}
		return channelID, messageID, prize, 0, "", nil
	}

	var winnersCount int
	switch w := giveaway["winners"].(type) {
	case int32:
		winnersCount = int(w)
	case int64:
		winnersCount = int(w)
	case int:
		winnersCount = w
	default:
		winnersCount = 1
	}

	if winnersCount > len(userIDs) {
		winnersCount = len(userIDs)
	}

	rand.Seed(time.Now().UnixNano())
	perm := rand.Perm(len(userIDs))
	selected := make([]string, 0, winnersCount)
	for i := 0; i < winnersCount; i++ {
		selected = append(selected, userIDs[perm[i]])
	}

	obj := giveaway["_id"]
	selInterface := make([]interface{}, len(selected))
	for i, v := range selected {
		selInterface[i] = v
	}
	collection.UpdateOne(context.Background(), bson.M{"_id": obj}, bson.M{"$set": bson.M{"status": "ended", "selectedWinners": selInterface}})

	mentions := ""
	for i, id := range selected {
		if i > 0 {
			mentions += ", "
		}
		mentions += "<@" + id + ">"
	}

	embed := &discordgo.MessageEmbed{
		Title:       prize,
		Description: fmt.Sprintf("Ended: <t:%d:R> (<t:%d:f>)\nHosted by: <@%s>\n**Winners:** %s\n**Entries:** %d", time.Now().Unix(), giveaway["createdBy"], mentions, participantsCount),
		Color:       0x2F3136,
		Footer:      &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("Ended at: %s", time.Now().Format("02/01/2006 15:04"))},
	}
	embeds := []*discordgo.MessageEmbed{embed}
	components := []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{
					Label:    "",
					Emoji:    &discordgo.ComponentEmoji{Name: "🎉"},
					Style:    discordgo.SecondaryButton,
					CustomID: "giveaway_ended_" + fmt.Sprint(obj),
					Disabled: true,
				},
			},
		},
	}
	if channelID != "" && messageID != "" {
		s.ChannelMessageEditComplex(&discordgo.MessageEdit{
			Channel:    channelID,
			ID:         messageID,
			Embeds:     &embeds,
			Components: &components,
		})
	}

	if len(selected) > 0 {
		msgContent := fmt.Sprintf("Congratulations %s! You won the **%s**!", mentions, prize)
		s.ChannelMessageSend(channelID, msgContent)
	}

	return channelID, messageID, prize, participantsCount, mentions, nil
}
