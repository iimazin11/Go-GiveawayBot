package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"gobot/commands/general"
	"gobot/commands/giveaway"
	"gobot/db"
	"gobot/events"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	token := os.Getenv("TOKEN")

	if token == "" {
		log.Fatal("Error: TOKEN not found in .env")
	}

	// Connect to MongoDB
	mongoURI := os.Getenv("MONGO")
	err = db.Connect(mongoURI, "GiveawayGo")
	if err != nil {
		log.Fatal("Error connecting to MongoDB:", err)
	}
	defer db.Disconnect()

	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal("Error creating bot:", err)
	}

	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent | discordgo.IntentsGuildMessageReactions

	dg.AddHandler(events.Ready)
	dg.AddHandler(events.InteractionCreate)
	dg.AddHandler(events.MessageReactionAdd)

	err = dg.Open()
	if err != nil {
		log.Fatal("Error connecting to Discord:", err)
	}
	defer dg.Close()

	go giveaway.ReconcileEndedGiveaways(dg)

	commands := append(general.Commands, giveaway.Commands...)

	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, cmd := range commands {
		registeredCmd, err := dg.ApplicationCommandCreate(dg.State.User.ID, "", cmd)
		if err != nil {
			log.Printf("Error creating command %v: %v", cmd.Name, err)
		}
		registeredCommands[i] = registeredCmd
	}

	log.Println("Bot is running... Press Ctrl+C to stop")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop

	log.Println("Bot stopped")
}
