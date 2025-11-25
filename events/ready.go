package events

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func Ready(s *discordgo.Session, r *discordgo.Ready) {
	log.Printf("Bot is online: %v#%v", s.State.User.Username, s.State.User.Discriminator)
	
	s.UpdateGameStatus(0, "with slash commands")
}