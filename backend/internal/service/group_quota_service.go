package service

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"
)

// GroupQuotaWindow is a sanitized, group-level view of one upstream quota
// window. Percentages are intentionally used because upstream providers expose
// different units (requests, tokens, credits, or only a utilization ratio).
// RemainingPercent is the lowest remaining percentage among accounts that
// reported this window, so the group view never overstates the most constrained
// part of the pool.
type GroupQuotaWindow struct {
	Window           string     `json:"window"`
	Label            string     `json:"label,omitempty"`
	RemainingPercent float64    `json:"remaining_percent"`
	KnownAccounts    int        `json:"known_accounts"`
	ResetAt          *time.Time `json:"reset_at,omitempty"`
}

// GroupQuotaBalance is an aggregate balance for pay-as-you-go upstreams.
type GroupQuotaBalance struct {
	Currency string  `json:"currency"`
	Balance  float64 `json:"balance"`
}

// GroupQuotaSummary is safe for ordinary users. It contains no account IDs,
// account names, credentials, or upstream error text.
type GroupQuotaSummary struct {
	GroupID              int64               `json:"group_id"`
	GroupName            string              `json:"group_name"`
	Platform             string              `json:"platform"`
	AccountCount         int                 `json:"account_count"`
	AccountsWithQuota    int                 `json:"accounts_with_quota"`
	Status               string              `json:"status"` // available, partial, unknown
	Windows              []GroupQuotaWindow  `json:"windows"`
	Balances             []GroupQuotaBalance `json:"balances,omitempty"`
	FetchedAt            *time.Time          `json:"fetched_at,omitempty"`
	I18n                 GroupI18n            `json:"-"`
}

// GroupQuotaService aggregates the existing per-account quota fetcher over
// groups visible to the current user. It deliberately uses the fetcher's cache
// so opening the panel does not probe every upstream on every request.
type GroupQuotaService struct {
	apiKeys  *APIKeyService
	accounts AccountRepository
	fetcher  *ChannelMonitorQuotaFetcher
}

func NewGroupQuotaService(
	apiKeys *APIKeyService,
	accounts AccountRepository,
	fetcher *ChannelMonitorQuotaFetcher,
) *GroupQuotaService {
	return &GroupQuotaService{apiKeys: apiKeys, accounts: accounts, fetcher: fetcher}
}

// ListForUser returns quota summaries for all active groups the user may use.
func (s *GroupQuotaService) ListForUser(ctx context.Context, userID int64) ([]GroupQuotaSummary, error) {
	if s == nil || s.apiKeys == nil || s.accounts == nil || s.fetcher == nil {
		return []GroupQuotaSummary{}, nil
	}

	groups, err := s.apiKeys.GetAvailableGroups(ctx, userID)
	if err != nil {
		return nil, err
	}
	// Quota probes are supplemental UI data. Bound the whole aggregation so a
	// slow upstream cannot hold the panel request indefinitely; the fetcher keeps
	// successful results in its cache for the next refresh.
	quotaCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	result := make([]GroupQuotaSummary, len(groups))
	for i := range groups {
		group := groups[i]
		result[i] = GroupQuotaSummary{
			GroupID:   group.ID,
			GroupName: group.Name,
			Platform:  group.Platform,
			Status:    "unknown",
			Windows:   []GroupQuotaWindow{},
			I18n:      group.I18n,
		}
		accounts, listErr := s.accounts.ListByGroup(ctx, group.ID)
		if listErr != nil {
			continue
		}
		result[i].AccountCount = len(accounts)
		result[i] = s.aggregateGroup(quotaCtx, result[i], accounts)
	}
	return result, nil
}

type quotaWindowAccumulator struct {
	remaining float64
	known     int
	resetAt   *time.Time
}

func (s *GroupQuotaService) aggregateGroup(ctx context.Context, summary GroupQuotaSummary, accounts []Account) GroupQuotaSummary {
	// A small bound prevents one user with a large account pool from creating an
	// unbounded burst of upstream quota probes.
	const maxConcurrentFetches = 8
	sem := make(chan struct{}, maxConcurrentFetches)
	var mu sync.Mutex
	accum := make(map[string]*quotaWindowAccumulator)
	balances := make(map[string]float64)
	var fetchedAt *time.Time
	knownAccounts := 0
	var wg sync.WaitGroup

	for i := range accounts {
		account := accounts[i]
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			snapshot := s.fetcher.Fetch(ctx, account.ID)
			if snapshot == nil || !snapshot.Success {
				return
			}
			hasQuotaData := len(snapshot.Tiers) > 0 || snapshot.Balance != nil || len(snapshot.Balances) > 0
			if !hasQuotaData {
				return
			}

			mu.Lock()
			defer mu.Unlock()
			knownAccounts++
			if snapshot.FetchedAt.After(time.Time{}) && (fetchedAt == nil || snapshot.FetchedAt.After(*fetchedAt)) {
				fetched := snapshot.FetchedAt
				fetchedAt = &fetched
			}
			for _, tier := range snapshot.Tiers {
				key := tier.Window + "\x00" + tier.Label
				remaining := clampPercent(100 - tier.UsedPercent)
				entry := accum[key]
				if entry == nil {
					entry = &quotaWindowAccumulator{remaining: remaining}
					accum[key] = entry
				} else if remaining < entry.remaining {
					entry.remaining = remaining
				}
				entry.known++
				if tier.ResetAt != "" {
					if reset, err := time.Parse(time.RFC3339, tier.ResetAt); err == nil && (entry.resetAt == nil || reset.Before(*entry.resetAt)) {
						entry.resetAt = &reset
					}
				}
			}
			if snapshot.Balance != nil && len(snapshot.Balances) == 0 {
				currency := snapshot.Currency
				if currency == "" {
					currency = "unknown"
				}
				balances[currency] += *snapshot.Balance
			}
			for _, balance := range snapshot.Balances {
				currency := balance.Currency
				if currency == "" {
					currency = "unknown"
				}
				balances[currency] += balance.Balance
			}
		}()
	}
	wg.Wait()

	windows := make([]GroupQuotaWindow, 0, len(accum))
	for key, entry := range accum {
		parts := splitQuotaWindowKey(key)
		windows = append(windows, GroupQuotaWindow{
			Window:           parts[0],
			Label:            parts[1],
			RemainingPercent: entry.remaining,
			KnownAccounts:    entry.known,
			ResetAt:          entry.resetAt,
		})
	}
	sort.Slice(windows, func(i, j int) bool {
		if windows[i].Window == windows[j].Window {
			return windows[i].Label < windows[j].Label
		}
		return windows[i].Window < windows[j].Window
	})

	balancesOut := make([]GroupQuotaBalance, 0, len(balances))
	for currency, balance := range balances {
		balancesOut = append(balancesOut, GroupQuotaBalance{Currency: currency, Balance: balance})
	}
	sort.Slice(balancesOut, func(i, j int) bool { return balancesOut[i].Currency < balancesOut[j].Currency })

	summary.AccountsWithQuota = knownAccounts
	summary.Windows = windows
	summary.Balances = balancesOut
	summary.FetchedAt = fetchedAt
	switch {
	case knownAccounts == 0:
		summary.Status = "unknown"
	case knownAccounts < summary.AccountCount:
		summary.Status = "partial"
	default:
		summary.Status = "available"
	}
	return summary
}

func clampPercent(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func splitQuotaWindowKey(key string) [2]string {
	for i := 0; i < len(key); i++ {
		if key[i] == 0 {
			return [2]string{key[:i], key[i+1:]}
		}
	}
	return [2]string{key, ""}
}
