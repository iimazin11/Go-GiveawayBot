package events

// Reactions are not used for participation anymore. Buttons handle entries.
// This file intentionally left as a no-op to ignore reaction events.

import "github.com/bwmarrin/discordgo"

func MessageReactionAdd(s *discordgo.Session, mra *discordgo.MessageReactionAdd) {
	// intentionally no-op
	_ = s
	_ = mra
}
