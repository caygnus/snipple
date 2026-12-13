package ai

import (
	"strings"

	"github.com/shopspring/decimal"
)

type Price struct {
	InPerM, OutPerM, InPerMLong, OutPerMLong, PerSecond decimal.Decimal
	LongAbove                                           int64
}

const (
	sonnetModel   = "claude-sonnet-5-5"
	unpricedMark  = "unpriced:"
	microsPerUSD  = 1_000_000
	longThreshold = 100_000
)

func DefaultPrices() map[string]Price {
	d := decimal.RequireFromString

	return map[string]Price{
		"claude-haiku-5-5":      {InPerM: d("0.10"), OutPerM: d("0.50"), InPerMLong: d("0.50"), OutPerMLong: d("2.50"), LongAbove: longThreshold},
		sonnetModel:             {InPerM: d("2"), OutPerM: d("10")},
		"voyage/voyage-4":       {InPerM: d("0.06")},
		"openai/gpt-transcribe": {PerSecond: d("0.000075")},
	}
}

type priced struct {
	Price
	model string
}

func (c *Client) price(model string) priced {
	if p, ok := c.prices[model]; ok {
		return priced{p, model}
	}
	if _, bare, ok := strings.Cut(model, "/"); ok {
		if p, ok := c.prices[bare]; ok {
			return priced{p, model}
		}
	}

	return priced{c.prices[sonnetModel], unpricedMark + model}
}

func (p Price) micros(in, out int64, seconds int) int64 {
	inRate, outRate := p.InPerM, p.OutPerM
	if p.LongAbove > 0 && in > p.LongAbove {
		inRate, outRate = p.InPerMLong, p.OutPerMLong
	}
	usd := decimal.NewFromInt(in).Mul(inRate).
		Add(decimal.NewFromInt(out).Mul(outRate)).
		Add(decimal.NewFromInt(int64(seconds)).Mul(p.PerSecond).Mul(decimal.NewFromInt(microsPerUSD)))

	return usd.Ceil().IntPart()
}
