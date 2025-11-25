package giveaway

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"gobot/db"

	"github.com/bwmarrin/discordgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func HandleListPagination(s *discordgo.Session, i *discordgo.InteractionCreate) {
	componentID := i.MessageComponentData().CustomID

	parts := strings.Split(componentID, "_")
	if len(parts) < 3 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Invalid pagination action.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	direction := parts[2]
	currentPage, err := strconv.Atoi(parts[3])
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Invalid page number.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	collection := db.DB.Collection("giveaways")

	opts := options.Find().SetSort(bson.M{"endTime": -1})
	cursor, err := collection.Find(context.Background(), bson.M{"guildId": i.GuildID}, opts)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Failed to retrieve giveaways!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	var giveaways []bson.M
	err = cursor.All(context.Background(), &giveaways)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Failed to process giveaways!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	const pageSize = 5
	totalPages := (len(giveaways) + pageSize - 1) / pageSize

	var nextPage int
	if direction == "next" {
		nextPage = currentPage + 1
	} else if direction == "prev" {
		nextPage = currentPage - 1
	}

	if nextPage < 0 || nextPage >= totalPages {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ Invalid page!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	startIdx := nextPage * pageSize
	endIdx := startIdx + pageSize
	if endIdx > len(giveaways) {
		endIdx = len(giveaways)
	}

	fields := make([]*discordgo.MessageEmbedField, 0)
	for displayIdx, idx := 0, startIdx; idx < endIdx; displayIdx, idx = displayIdx+1, idx+1 {
		giveaway := giveaways[idx]
		id := giveaway["messageId"]
		channel := ""
		if ch, ok := giveaway["channelId"].(string); ok {
			channel = ch
		}
		prize := giveaway["prize"].(string)
		status := giveaway["status"].(string)

		var participants int
		if parts, ok := giveaway["participants"].(primitive.A); ok {
			participants = len(parts)
		}

		winners := giveaway["winners"]

		field := &discordgo.MessageEmbedField{
			Name:   fmt.Sprintf("Giveaway #%d (%s)", idx+1, status),
			Value:  fmt.Sprintf("**Prize:** %s\n**Winners:** %v\n**Participants:** %d\n**Channel:** <#%s>\n**ID:** `%v`", prize, winners, participants, channel, id),
			Inline: false,
		}
		fields = append(fields, field)
	}

	embed := &discordgo.MessageEmbed{
		Title:       "📋 Giveaways List",
		Fields:      fields,
		Color:       0x5865F2,
		Description: fmt.Sprintf("Page %d of %d | Total Giveaways: %d", nextPage+1, totalPages, len(giveaways)),
	}

	components := []discordgo.MessageComponent{}
	if totalPages > 1 {
		prevDisabled := nextPage == 0
		nextDisabled := nextPage == totalPages-1

		components = append(components, discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{
					Label:    "← Previous",
					Style:    discordgo.SecondaryButton,
					CustomID: fmt.Sprintf("glist_prev_%d", nextPage),
					Disabled: prevDisabled,
				},
				discordgo.Button{
					Label:    "Next →",
					Style:    discordgo.SecondaryButton,
					CustomID: fmt.Sprintf("glist_next_%d", nextPage),
					Disabled: nextDisabled,
				},
			},
		})
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{
			Embeds:     []*discordgo.MessageEmbed{embed},
			Components: components,
		},
	})
}
