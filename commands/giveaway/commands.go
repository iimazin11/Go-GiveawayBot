package giveaway

import "github.com/bwmarrin/discordgo"

var Commands = []*discordgo.ApplicationCommand{
	StartCommand,
	EndCommand,
	RerollCommand,
	ListCommand,
}

var Handlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
	"gstart":  StartHandler,
	"gend":    EndHandler,
	"greroll": RerollHandler,
	"glist":   ListHandler,
}
