package general

import "github.com/bwmarrin/discordgo"

var Commands = []*discordgo.ApplicationCommand{
	PingCommand,
}

var Handlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
	"ping": PingHandler,
}