package algorithm

import "sort"

type HandKind uint8

const (
	HandInvalid HandKind = iota
	HandSingle
	HandPair
	HandTriple
	HandStraight
	HandTripleWithSingle
	HandConsecutivePairs
	HandBomb
	HandRocket
)

type Validation struct {
	Valid bool
	Kind  HandKind
	Rank  int
	Size  int
}

// ValidateCards accepts the canonical card values used by the protocol:
// ranks 3-15 plus small/big jokers 52 and 53.
func ValidateCards(cards []int) Validation {
	if len(cards) == 0 {
		return Validation{Kind: HandInvalid}
	}
	counts := make(map[int]int, len(cards))
	for _, card := range cards {
		if (card < 3 || card > 15) && card != 52 && card != 53 {
			return Validation{Kind: HandInvalid}
		}
		counts[card]++
		if counts[card] > 4 || (card >= 52 && counts[card] > 1) {
			return Validation{Kind: HandInvalid}
		}
	}
	if len(cards) == 2 && counts[52] == 1 && counts[53] == 1 {
		return Validation{Valid: true, Kind: HandRocket, Rank: 53, Size: len(cards)}
	}
	if len(cards) == 1 {
		return Validation{Valid: true, Kind: HandSingle, Rank: cards[0], Size: len(cards)}
	}
	if len(cards) == 2 && len(counts) == 1 {
		return Validation{Valid: true, Kind: HandPair, Rank: cards[0], Size: len(cards)}
	}
	if len(cards) == 3 && len(counts) == 1 {
		return Validation{Valid: true, Kind: HandTriple, Rank: cards[0], Size: len(cards)}
	}
	if len(cards) == 4 && len(counts) == 2 {
		for value, count := range counts {
			if count == 3 {
				return Validation{Valid: true, Kind: HandTripleWithSingle, Rank: value, Size: len(cards)}
			}
		}
	}
	if len(cards) == 4 && len(counts) == 1 {
		return Validation{Valid: true, Kind: HandBomb, Rank: cards[0], Size: len(cards)}
	}
	if len(cards) >= 6 && len(cards)%2 == 0 {
		values := make([]int, 0, len(counts))
		for value, count := range counts {
			if value >= 15 || count != 2 {
				values = nil
				break
			}
			values = append(values, value)
		}
		if len(values) >= 3 {
			sort.Ints(values)
			for i := 1; i < len(values); i++ {
				if values[i] != values[i-1]+1 {
					values = nil
					break
				}
			}
			if len(values) >= 3 {
				return Validation{Valid: true, Kind: HandConsecutivePairs, Rank: values[len(values)-1], Size: len(cards)}
			}
		}
	}
	if len(cards) >= 5 {
		values := make([]int, 0, len(counts))
		for value, count := range counts {
			if value >= 15 || count != 1 {
				return Validation{Kind: HandInvalid}
			}
			values = append(values, value)
		}
		sort.Ints(values)
		if len(values) == len(cards) {
			for i := 1; i < len(values); i++ {
				if values[i] != values[i-1]+1 {
					return Validation{Kind: HandInvalid}
				}
			}
			return Validation{Valid: true, Kind: HandStraight, Rank: values[len(values)-1], Size: len(cards)}
		}
	}
	return Validation{Kind: HandInvalid}
}
