package giveaway

import (
	"context"
	"fmt"

	"gobot/db"

	"github.com/bwmarrin/discordgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ListCommand = &discordgo.ApplicationCommand{
	Name:        "glist",
	Description: "List all giveaways",
}

func ListHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Member.Permissions&discordgo.PermissionManageGuild == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ You need the Manage Server (MANAGE_GUILD) permission to use this command.",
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
			},
		})
		return
	}

	if len(giveaways) == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "📋 No giveaways found!",
			},
		})
		return
	}

	const pageSize = 5
	totalPages := (len(giveaways) + pageSize - 1) / pageSize

	fields := make([]*discordgo.MessageEmbedField, 0)
	for idx := 0; idx < pageSize && idx < len(giveaways); idx++ {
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
		Description: fmt.Sprintf("Page 1 of %d | Total Giveaways: %d", totalPages, len(giveaways)),
	}

	components := []discordgo.MessageComponent{}
	if totalPages > 1 {
		components = append(components, discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{
					Label:    "← Previous",
					Style:    discordgo.SecondaryButton,
					CustomID: "glist_prev_0",
					Disabled: true,
				},
				discordgo.Button{
					Label:    "Next →",
					Style:    discordgo.SecondaryButton,
					CustomID: "glist_next_0",
				},
			},
		})
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds:     []*discordgo.MessageEmbed{embed},
			Components: components,
		},
	})
}
