// Package command defines /ping create and its modal.
package command

import (
	"strconv"
	"time"

	"github.com/disgoorg/disgo/discord"

	"ping-groups/internal/group"
)

const (
	Name     = "ping"
	Create   = "create"
	ModalID  = "create"
	inName   = "name"
	inDesc   = "description"
	inLength = "duration"
	inCustom = "custom"
	inSlots  = "slots"
)

var Commands = []discord.ApplicationCommandCreate{
	discord.SlashCommandCreate{
		Name:        Name,
		Description: "Ping groups",
		Contexts:    []discord.InteractionContextType{discord.InteractionContextTypeGuild},
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionSubCommand{Name: Create, Description: "Start a ping group in this channel"},
		},
	},
}

func Modal() discord.ModalCreate {
	opt := discord.NewStringSelectMenuOption
	return discord.NewModalCreate(ModalID, "New ping group").
		AddLabel("Name", discord.NewShortTextInput(inName).
			WithMinLength(group.NameMin).WithMaxLength(group.NameMax).WithRequired(true)).
		AddLabel("Description", discord.NewParagraphTextInput(inDesc).
			WithMaxLength(group.DescriptionMax).WithRequired(false)).
		AddLabel("Duration", discord.NewStringSelectMenu(inLength, "How long",
			opt("1 hour", "1h").WithDefault(true), opt("3 hours", "3h"),
			opt("Tonight (02:00 New York)", "tonight"), opt("24 hours", "24h"),
			opt("Custom (below)", "custom"))).
		AddLabel("Custom duration", discord.NewShortTextInput(inCustom).
			WithPlaceholder("15m to 72h, like 90m").WithMaxLength(16).WithRequired(false)).
		AddLabel("Max slots", discord.NewStringSelectMenu(inSlots, "Slots",
			opt("No limit", "0").WithDefault(true), opt("4", "4"), opt("8", "8")))
}

// Parse reads a submitted modal into a group without Discord IDs.
func Parse(data discord.ModalSubmitInteractionData, now time.Time) (group.Group, error) {
	name, err := group.ValidName(data.Text(inName))
	if err != nil {
		return group.Group{}, err
	}
	ends, err := group.EndsAt(first(data.StringValues(inLength)), data.Text(inCustom), now)
	if err != nil {
		return group.Group{}, err
	}
	slots, _ := strconv.Atoi(first(data.StringValues(inSlots)))
	if slots != 4 && slots != 8 {
		slots = 0
	}
	return group.Group{Name: name, Description: data.Text(inDesc), EndsAt: ends, Slots: slots}, nil
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}
