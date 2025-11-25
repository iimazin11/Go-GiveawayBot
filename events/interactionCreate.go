package events

import (
	"log"

	"gobot/commands/general"
	"gobot/commands/giveaway"

	"github.com/bwmarrin/discordgo"
)

var commandHandlers = make(map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate))

func init() {
	for name, handler := range general.Handlers {
		commandHandlers[name] = handler
	}
	for name, handler := range giveaway.Handlers {
		commandHandlers[name] = handler
	}
}

func InteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type == discordgo.InteractionApplicationCommand {
		commandName := i.ApplicationCommandData().Name
		if handler, ok := commandHandlers[commandName]; ok {
			log.Printf("Command executed: %v by %v", commandName, i.Member.User.Username)
			handler(s, i)
		}
	} else if i.Type == discordgo.InteractionMessageComponent {
		componentID := i.MessageComponentData().CustomID
		log.Printf("Button pressed: %v by %v", componentID, i.Member.User.Username)

		if len(componentID) > 14 && componentID[:14] == "giveaway_join_" {
			giveaway.HandleGiveawayJoinButton(s, i)
		} else if len(componentID) > 15 && componentID[:15] == "giveaway_leave_" {
			giveaway.HandleGiveawayLeaveButton(s, i)
		} else if len(componentID) > 5 && (componentID[:10] == "glist_next_" || componentID[:10] == "glist_prev_") {
			giveaway.HandleListPagination(s, i)
		}
	}
}
