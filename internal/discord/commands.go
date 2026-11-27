package discord

import (
	"fmt"
	"sort"

	"github.com/bwmarrin/discordgo"
)

var commands = []*discordgo.ApplicationCommand{
	{
		Name:        "market-status",
		Description: "Check the market status",
	},
	{
		Name:        "daily-quotation",
		Description: "Get the daily quotation for a symbol",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "symbol",
				Description: "Stock ticker symbol",
				Required:    true,
			},
		},
	},
	{
		Name:        "search",
		Description: "Search information about a stock",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "stock",
				Description: "Search for a stock",
				Required:    true,
			},
		},
	},
}

func (d *DiscordClient) handleInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	switch i.ApplicationCommandData().Name {
	case "market-status":
		d.commandMarketStatus(i)

	case "daily-quotation":
		d.commandDailyQuotation(i)

	case "search":
		d.commandSearch(i)
	}
}

func (d *DiscordClient) commandMarketStatus(i *discordgo.InteractionCreate) {
	marketStatus, err := d.stockAPIClient.GetMarketStatus()
	if err != nil {
		d.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Failed to fetch market status.",
			},
		})
		return
	}
	var embedFields []*discordgo.MessageEmbedField
	for _, market := range marketStatus.Markets {
		embedFields = append(embedFields, &discordgo.MessageEmbedField{
			Name:   market.MarketType + ": " + market.PrimaryExchanges,
			Value:  market.CurrentStatus,
			Inline: true,
		})
	}
	d.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{{
				Title:       "Market Status",
				Description: marketStatus.Endpoint,
				Fields:      embedFields,
			}},
		},
	})
}

func (d *DiscordClient) commandDailyQuotation(i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	symbol := options[0].StringValue()
	timeSeriesDaily, err := d.stockAPIClient.GetTimeSeriesDailyForSymbol(symbol)
	if err != nil {
		d.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Failed to fetch daily quotation for your ticker.",
			},
		})
		return
	}
	// maps do not preserve order, so reorder to get the latest keys
	keys := make([]string, 0, len(timeSeriesDaily.TimeSeries))
	for k := range timeSeriesDaily.TimeSeries {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	var embedFields []*discordgo.MessageEmbedField
	for j, day := range keys {
		if j > 9 {
			break
		}
		formattedValue := fmt.Sprintf("Open: %s\nHigh: %s\nLow: %s\nClose: %s\nVolume: %s", timeSeriesDaily.TimeSeries[day].Open, timeSeriesDaily.TimeSeries[day].High, timeSeriesDaily.TimeSeries[day].Low, timeSeriesDaily.TimeSeries[day].Close, timeSeriesDaily.TimeSeries[day].Volume)
		embedFields = append(embedFields, &discordgo.MessageEmbedField{
			Name:   day,
			Value:  formattedValue,
			Inline: false,
		})
	}
	d.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{{
				Title:       "Quotation for " + symbol,
				Description: "Last 10 days",
				Fields:      embedFields,
			}},
		},
	})
}

func (d *DiscordClient) commandSearch(i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	symbol := options[0].StringValue()
	bestMatches, err := d.stockAPIClient.TyckerSearch(symbol)
	if err != nil {
		d.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Failed to fetch information for your ticker.",
			},
		})
		return
	}
	var embedFields []*discordgo.MessageEmbedField
	for _, match := range bestMatches.BestMatches {
		formattedValue := fmt.Sprintf("Symbol: %s\nType: %s\nRegion: %s\nMarket open: %s\nMarket close: %s\nTimezone: %s\n Currency: %s\nMatch score: %s", match.Symbol, match.Type, match.Region, match.MarketOpen, match.MarketClose, match.Timezone, match.Currency, match.MatchScore)
		embedFields = append(embedFields, &discordgo.MessageEmbedField{
			Name:   match.Name,
			Value:  formattedValue,
			Inline: false,
		})
	}
	d.session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{{
				Title:       "Information for " + symbol,
				Description: "Closest matches",
				Fields:      embedFields,
			}},
		},
	})
}
