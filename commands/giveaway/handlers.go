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

func AutoEndGiveaway(s *discordgo.Session, objID string, channelID string, messageID string) error {
	collection := db.DB.Collection("giveaways")

	objIDFromHex, err := primitive.ObjectIDFromHex(objID)
	if err != nil {
		return err
	}

	var giveaway bson.M
	err = collection.FindOne(context.Background(), bson.M{"_id": objIDFromHex}).Decode(&giveaway)
	if err != nil {
		return err
	}

	var participants []string
	if parts, ok := giveaway["participants"].(primitive.A); ok {
		for _, p := range parts {
			if idStr, ok := p.(string); ok {
				participants = append(participants, idStr)
			}
		}
	}

	prize, _ := giveaway["prize"].(string)

	if len(participants) == 0 {
		embed := &discordgo.MessageEmbed{
			Title:       prize,
			Description: fmt.Sprintf("Ended: <t:%d:R> (<t:%d:f>)\nHosted by: <@%s>\n**Winners:** No participants\n**Entries:** 0", time.Now().Unix(), giveaway["createdBy"]),
			Color:       0x2F3136,
			Footer: &discordgo.MessageEmbedFooter{
				Text: fmt.Sprintf("Ended at: %s", time.Now().Format("02/01/2006 15:04")),
			},
		}
		embeds := []*discordgo.MessageEmbed{embed}
		components := []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.Button{
						Label:    "",
						Emoji:    &discordgo.ComponentEmoji{Name: "🎉"},
						Style:    discordgo.SecondaryButton,
						CustomID: "giveaway_ended_" + objID,
						Disabled: true,
					},
				},
			},
		}
		s.ChannelMessageEditComplex(&discordgo.MessageEdit{
			Channel:    channelID,
			ID:         messageID,
			Embeds:     &embeds,
			Components: &components,
		})
		collection.UpdateOne(context.Background(), bson.M{"_id": objIDFromHex}, bson.M{"$set": bson.M{"status": "ended"}})
		return nil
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

	if winnersCount > len(participants) {
		winnersCount = len(participants)
	}

	rand.Seed(time.Now().UnixNano())
	perm := rand.Perm(len(participants))
	winners := make([]string, winnersCount)
	for i := 0; i < winnersCount; i++ {
		winners[i] = participants[perm[i]]
	}

	winnersText := ""
	for i, w := range winners {
		if i > 0 {
			winnersText += ", "
		}
		winnersText += "<@" + w + ">"
	}

	winnerInterfaces := make([]interface{}, len(winners))
	for i, w := range winners {
		winnerInterfaces[i] = w
	}
	collection.UpdateOne(context.Background(), bson.M{"_id": objIDFromHex}, bson.M{
		"$set": bson.M{
			"status":          "ended",
			"selectedWinners": winnerInterfaces,
		},
	})

	embed := &discordgo.MessageEmbed{
		Title:       prize,
		Description: fmt.Sprintf("Ended: <t:%d:R> (<t:%d:f>)\nHosted by: <@%s>\n**Winners:** %s\n**Entries:** %d", time.Now().Unix(), giveaway["createdBy"], winnersText, len(participants)),
		Color:       0x2F3136,
		Footer: &discordgo.MessageEmbedFooter{
			Text: fmt.Sprintf("Ended at: %s", time.Now().Format("02/01/2006 15:04")),
		},
	}
	embeds := []*discordgo.MessageEmbed{embed}
	components := []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{
					Label:    "🎉 Ended",
					Style:    discordgo.SecondaryButton,
					CustomID: "giveaway_ended_" + objID,
					Disabled: true,
				},
			},
		},
	}

	s.ChannelMessageEditComplex(&discordgo.MessageEdit{
		Channel:    channelID,
		ID:         messageID,
		Embeds:     &embeds,
		Components: &components,
	})

	if len(winners) > 0 {
		mentions := ""
		for i, w := range winners {
			if i > 0 {
				mentions += ", "
			}
			mentions += "<@" + w + ">"
		}
		msgContent := fmt.Sprintf("Congratulations %s! You won the **%s**!", mentions, prize)
		msgRef := &discordgo.MessageReference{
			MessageID: messageID,
			ChannelID: channelID,
			GuildID:   "",
		}
		s.ChannelMessageSendReply(channelID, msgContent, msgRef)
	}

	return nil
}

func HandleGiveawayJoinButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	customID := i.MessageComponentData().CustomID
	var objID string

	if len(customID) > 14 {
		objID = customID[14:] // skip "giveaway_join_"
	} else {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Invalid button interaction.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	collection := db.DB.Collection("giveaways")
	objIDFromHex, err := primitive.ObjectIDFromHex(objID)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Giveaway not found.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	var giveaway bson.M
	err = collection.FindOne(context.Background(), bson.M{"_id": objIDFromHex}).Decode(&giveaway)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Giveaway not found.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	userID := i.Member.User.ID

	var participants primitive.A
	if parts, ok := giveaway["participants"].(primitive.A); ok {
		participants = parts
	}

	isParticipant := false
	for _, p := range participants {
		if pStr, ok := p.(string); ok && pStr == userID {
			isParticipant = true
			break
		}
	}

	if isParticipant {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "✅ You are already in this giveaway! Click the button below to leave.",
				Components: []discordgo.MessageComponent{
					discordgo.ActionsRow{
						Components: []discordgo.MessageComponent{
							discordgo.Button{
								Label:    "Leave Giveaway",
								Style:    discordgo.DangerButton,
								CustomID: "giveaway_leave_" + objID,
							},
						},
					},
				},
				Flags: discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	collection.UpdateOne(context.Background(), bson.M{"_id": objIDFromHex}, bson.M{
		"$addToSet": bson.M{"participants": userID},
	})

	collection.FindOne(context.Background(), bson.M{"_id": objIDFromHex}).Decode(&giveaway)
	var updatedParticipants primitive.A
	if parts, ok := giveaway["participants"].(primitive.A); ok {
		updatedParticipants = parts
	}

	prize, _ := giveaway["prize"].(string)
	winners, _ := giveaway["winners"].(int64)
	endTime := giveaway["endTime"].(primitive.DateTime).Time()
	createdBy, _ := giveaway["createdBy"].(string)

	newEmbed := &discordgo.MessageEmbed{
		Title:       prize,
		Description: fmt.Sprintf("Ends: <t:%d:R> (<t:%d:f>)\nHosted by: <@%s>\n**Winners:** %d\n**Entries:** %d", endTime.Unix(), endTime.Unix(), createdBy, winners, len(updatedParticipants)),
		Color:       0x5865F2,
		Footer: &discordgo.MessageEmbedFooter{
			Text: "Giveaway ended",
		},
	}

	s.ChannelMessageEditEmbed(i.ChannelID, i.Message.ID, newEmbed)

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ You have joined the giveaway!",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func HandleGiveawayLeaveButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	customID := i.MessageComponentData().CustomID
	var objID string

	if len(customID) > 15 {
		objID = customID[15:] // skip "giveaway_leave_"
	} else {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Invalid button interaction.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	collection := db.DB.Collection("giveaways")
	objIDFromHex, err := primitive.ObjectIDFromHex(objID)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Giveaway not found.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	userID := i.Member.User.ID

	collection.UpdateOne(context.Background(), bson.M{"_id": objIDFromHex}, bson.M{
		"$pull": bson.M{"participants": userID},
	})

	var giveaway bson.M
	collection.FindOne(context.Background(), bson.M{"_id": objIDFromHex}).Decode(&giveaway)

	var updatedParticipants primitive.A
	if parts, ok := giveaway["participants"].(primitive.A); ok {
		updatedParticipants = parts
	}

	prize, _ := giveaway["prize"].(string)
	winners, _ := giveaway["winners"].(int64)
	endTime := giveaway["endTime"].(primitive.DateTime).Time()
	createdBy, _ := giveaway["createdBy"].(string)

	newEmbed := &discordgo.MessageEmbed{
		Title:       prize,
		Description: fmt.Sprintf("Ends: <t:%d:R> (<t:%d:f>)\nHosted by: <@%s>\n**Winners:** %d\n**Entries:** %d", endTime.Unix(), endTime.Unix(), createdBy, winners, len(updatedParticipants)),
		Color:       0x5865F2,
		Footer: &discordgo.MessageEmbedFooter{
			Text: "Giveaway ended",
		},
	}

	s.ChannelMessageEditEmbed(i.ChannelID, i.Message.ID, newEmbed)

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ You have left the giveaway!",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
