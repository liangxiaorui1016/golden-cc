package data

import (
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"
)

type ArtworkPriority string

const (
	ArtworkPriorityHigh ArtworkPriority = "high"
	ArtworkPriorityLow  ArtworkPriority = "low"
)

var (
	artworkHostRe  = regexp.MustCompile(`(?i)^https://([^/?#]+)(?:[/?#]|$)`)
	trailingPortRe = regexp.MustCompile(`:[0-9]+$`)
	gtimgHostRe    = regexp.MustCompile(`(^|\.)gtimg\.cn$`)
)

func officialHeroID(heroID any) string {
	return "1" + jsString(heroID)
}

func (s *OfficialSeason) HeroPicture(heroID any) string {
	return s.HeroPictureByOfficialID(officialHeroID(heroID))
}

func (s *OfficialSeason) HeroPictureByOfficialID(officialID any) string {
	if s == nil {
		return ""
	}
	entry, ok := s.Heroes[jsString(officialID)]
	if !ok || entry == nil {
		return ""
	}
	return firstNonEmpty(entry.Str("picture"), entry.Str("icon"))
}

func (s *OfficialSeason) EquipPicture(equipID any) string {
	if s == nil {
		return ""
	}
	entry, ok := s.Equips[jsString(equipID)]
	if !ok || entry == nil {
		return ""
	}
	return firstNonEmpty(entry.Str("picture"), entry.Str("icon"))
}

func (s *OfficialSeason) TraitPicture(traitID any) string {
	if s == nil {
		return ""
	}
	entry, ok := s.Traits[jsString(traitID)]
	if !ok || entry == nil {
		return ""
	}
	return firstNonEmpty(entry.Str("picture"), entry.Str("icon"))
}

func (s *OfficialSeason) HexPicture(hexID any) string {
	if s == nil {
		return ""
	}
	entry, ok := s.Hexes[jsString(hexID)]
	if !ok || entry == nil {
		return ""
	}
	return firstNonEmpty(entry.Str("icon"), entry.Str("picture"))
}

func IsPrefetchableArtworkURL(value any) bool {
	text, ok := value.(string)
	if !ok || !strings.HasPrefix(text, "https://") {
		return false
	}
	match := artworkHostRe.FindStringSubmatch(text)
	if match == nil {
		return false
	}
	host := trailingPortRe.ReplaceAllString(strings.ToLower(match[1]), "")
	return gtimgHostRe.MatchString(host) || host == "jcc.qq.com" || host == "q.qlogo.cn"
}

func uniqueAllowed(values []any) []string {
	seen := map[string]bool{}
	var out []string
	for _, value := range values {
		if !IsPrefetchableArtworkURL(value) {
			continue
		}
		text := value.(string)
		if seen[text] {
			continue
		}
		seen[text] = true
		out = append(out, text)
	}
	return out
}

type ArtworkSchedulerOptions struct {
	Prefetch    func(url string) error
	Concurrency int
	CooldownMs  int
	MaxDone     int
	Now         func() time.Time
}

type ArtworkScheduler struct {
	mu             sync.Mutex
	prefetch       func(url string) error
	concurrency    int
	cooldown       time.Duration
	maxDone        int
	now            func() time.Time
	highQueue      []string
	lowQueue       []string
	queuedPriority map[string]ArtworkPriority
	inFlight       map[string]bool
	done           map[string]bool
	doneOrder      []string
	failedAt       map[string]time.Time
	idleWaiters    []chan struct{}
	active         int
}

func CreateArtworkScheduler(options ArtworkSchedulerOptions) *ArtworkScheduler {
	prefetch := options.Prefetch
	if prefetch == nil {
		prefetch = PrefetchImage
	}
	concurrency := options.Concurrency
	if concurrency == 0 {
		concurrency = 3
	}
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 4 {
		concurrency = 4
	}
	cooldownMs := options.CooldownMs
	if cooldownMs <= 0 {
		cooldownMs = 30000
	}
	maxDone := options.MaxDone
	if maxDone <= 0 {
		maxDone = 2000
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	return &ArtworkScheduler{
		prefetch:       prefetch,
		concurrency:    concurrency,
		cooldown:       time.Duration(cooldownMs) * time.Millisecond,
		maxDone:        maxDone,
		now:            now,
		queuedPriority: map[string]ArtworkPriority{},
		inFlight:       map[string]bool{},
		done:           map[string]bool{},
		failedAt:       map[string]time.Time{},
	}
}

func (s *ArtworkScheduler) hasQueuedLocked() bool {
	for _, url := range s.highQueue {
		if s.queuedPriority[url] == ArtworkPriorityHigh {
			return true
		}
	}
	for _, url := range s.lowQueue {
		if s.queuedPriority[url] == ArtworkPriorityLow {
			return true
		}
	}
	return false
}

func (s *ArtworkScheduler) settleIdleLocked() {
	if s.active != 0 || s.hasQueuedLocked() || len(s.idleWaiters) == 0 {
		return
	}
	waiters := s.idleWaiters
	s.idleWaiters = nil
	for _, waiter := range waiters {
		close(waiter)
	}
}

func (s *ArtworkScheduler) nextURLLocked() (string, bool) {
	for len(s.highQueue) > 0 {
		url := s.highQueue[0]
		s.highQueue = s.highQueue[1:]
		if s.queuedPriority[url] != ArtworkPriorityHigh {
			continue
		}
		delete(s.queuedPriority, url)
		return url, true
	}
	for len(s.lowQueue) > 0 {
		url := s.lowQueue[0]
		s.lowQueue = s.lowQueue[1:]
		if s.queuedPriority[url] != ArtworkPriorityLow {
			continue
		}
		delete(s.queuedPriority, url)
		return url, true
	}
	return "", false
}

func (s *ArtworkScheduler) callPrefetch(url string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = errors.New("图片预取失败")
		}
	}()
	return s.prefetch(url)
}

func (s *ArtworkScheduler) runOne(url string) {
	err := s.callPrefetch(url)
	s.mu.Lock()
	if err == nil {
		if !s.done[url] {
			s.done[url] = true
			s.doneOrder = append(s.doneOrder, url)
		}
		for len(s.doneOrder) > s.maxDone {
			oldest := s.doneOrder[0]
			s.doneOrder = s.doneOrder[1:]
			delete(s.done, oldest)
		}
	} else {
		s.failedAt[url] = s.now()
	}
	delete(s.inFlight, url)
	s.active--
	s.pumpLocked()
	s.mu.Unlock()
}

func (s *ArtworkScheduler) pumpLocked() {
	for s.active < s.concurrency {
		url, ok := s.nextURLLocked()
		if !ok {
			break
		}
		s.inFlight[url] = true
		s.active++
		go s.runOne(url)
	}
	s.settleIdleLocked()
}

func (s *ArtworkScheduler) Enqueue(urls []string, priority ArtworkPriority) {
	if priority == "" {
		priority = ArtworkPriorityLow
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, url := range urls {
		if !IsPrefetchableArtworkURL(url) || s.done[url] || s.inFlight[url] {
			continue
		}
		if failed, ok := s.failedAt[url]; ok && s.now().Sub(failed) < s.cooldown {
			continue
		}
		if existing, ok := s.queuedPriority[url]; ok {
			if priority == ArtworkPriorityHigh && existing == ArtworkPriorityLow {
				s.queuedPriority[url] = ArtworkPriorityHigh
				s.highQueue = append(s.highQueue, url)
			}
			continue
		}
		s.queuedPriority[url] = priority
		if priority == ArtworkPriorityHigh {
			s.highQueue = append(s.highQueue, url)
		} else {
			s.lowQueue = append(s.lowQueue, url)
		}
	}
	s.pumpLocked()
}

func (s *ArtworkScheduler) WhenIdle() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	waiter := make(chan struct{})
	if s.active == 0 && !s.hasQueuedLocked() {
		close(waiter)
		return waiter
	}
	s.idleWaiters = append(s.idleWaiters, waiter)
	return waiter
}

var PrefetchImage = func(url string) error {
	return nil
}

var defaultScheduler = CreateArtworkScheduler(ArtworkSchedulerOptions{
	Prefetch: func(url string) error {
		return PrefetchImage(url)
	},
	Concurrency: 3,
})

func PrefetchArtwork(urls []string, priority ArtworkPriority) {
	if priority == "" {
		priority = ArtworkPriorityHigh
	}
	defaultScheduler.Enqueue(urls, priority)
}

func pushEntryURLs(entry OfficialSeasonEntry, urls *[]any) {
	if entry == nil {
		return
	}
	*urls = append(*urls, entry.Value("picture"), entry.Value("icon"))
}

func SeasonArtworkURLs(season *OfficialSeason) []string {
	if season == nil {
		return nil
	}
	var urls []any
	for _, entries := range []map[string]OfficialSeasonEntry{season.Heroes, season.Equips, season.Traits, season.Hexes} {
		for _, key := range sortedKeys(entries) {
			pushEntryURLs(entries[key], &urls)
		}
	}
	return uniqueAllowed(urls)
}

func CompsArtworkURLs(comps []CompSummary, season *OfficialSeason) []string {
	if season == nil {
		return nil
	}
	var urls []any
	for _, comp := range comps {
		for _, hero := range comp.Heroes {
			urls = append(urls, season.HeroPicture(hero.HeroID))
		}
		for _, trait := range comp.Traits {
			urls = append(urls, season.TraitPicture(trait.ID))
		}
		for _, equip := range comp.Equips {
			urls = append(urls, season.EquipPicture(equip.EquipID))
		}
	}
	return uniqueAllowed(urls)
}

type artworkRow interface {
	ArtworkURLs() []string
}

func StatsArtworkURLs[T artworkRow](rows []T) []string {
	var urls []any
	for _, row := range rows {
		for _, url := range row.ArtworkURLs() {
			urls = append(urls, url)
		}
	}
	return uniqueAllowed(urls)
}

func (r HeroStatsRow) ArtworkURLs() []string {
	urls := []string{r.Picture}
	for _, equip := range r.RecommendedEquips {
		urls = append(urls, equip.Picture)
	}
	return urls
}

func (r EquipStatsRow) ArtworkURLs() []string {
	urls := []string{r.Picture}
	for _, hero := range r.RecommendedHeroes {
		urls = append(urls, hero.Picture)
	}
	return urls
}

func (r HexStatsRow) ArtworkURLs() []string {
	return []string{r.Icon}
}

func (r TraitStatsRow) ArtworkURLs() []string {
	return []string{r.Picture}
}

func mainUnitsOf(lineup OfficialLineup) []OfficialLineupUnit {
	for _, level := range []string{"9", "8", "7", "6", "5", "4"} {
		if units, ok := lineup.Detail.LevelMap[level]; ok && len(units) > 0 {
			return units
		}
	}
	return lineup.Detail.HeroLocation
}

func OfficialLineupsArtworkURLs(lineups []OfficialLineup, season *OfficialSeason) []string {
	if season == nil {
		return nil
	}
	var urls []any
	for _, lineup := range lineups {
		for _, unit := range mainUnitsOf(lineup) {
			entry, ok := season.Heroes[jsString(unit.HeroID)]
			if ok {
				pushEntryURLs(entry, &urls)
			}
			for _, equipID := range strings.Split(unit.EquipmentID, ",") {
				if trimmed := strings.TrimSpace(equipID); trimmed != "" {
					urls = append(urls, season.EquipPicture(trimmed))
				}
			}
		}
		for _, raw := range []string{lineup.Detail.Hexbuff.Recomm, lineup.Detail.Hexbuff.Replace} {
			for _, hexID := range strings.Split(raw, ",") {
				if trimmed := strings.TrimSpace(hexID); trimmed != "" {
					urls = append(urls, season.HexPicture(trimmed))
				}
			}
		}
	}
	return uniqueAllowed(urls)
}
