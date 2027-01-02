package app

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	AiConfigKey         = "ai.model.config"
	AiSkillKeyPrefix    = "ai.skill."
	DefaultScheduleTime = "08:00"
	AiResultLimit       = 5
	AiDateLayout        = "2006-01-02"
	AiStampLayout       = "2006-01-02 15:04"
	AiScheduleLayout    = "15:04"
	AiSystemPrompt      = "你是金铲铲之战（金铲铲国服）的数据分析助手，只依据给定数据回答，用简洁中文、要点式输出。"
	AiNoConfigMessage   = "请先在设置页配置 AI 模型"
	AiDataNote          = "\n\n以下是当前数据：\n"

	aiSchedulerInterval = 30 * time.Second
	aiSummaryRunes      = 40
	aiRoleSystem        = "system"
	aiRoleUser          = "user"
)

type AiKV interface {
	Get(key string) (string, bool)
	Set(key, value string) error
}

type aiMemoryKV struct {
	mu    sync.Mutex
	items map[string]string
}

func newAiMemoryKV() *aiMemoryKV {
	return &aiMemoryKV{items: map[string]string{}}
}

func (m *aiMemoryKV) Get(key string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.items[key]
	return value, ok
}

func (m *aiMemoryKV) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[key] = value
	return nil
}

type AiRunResult struct {
	At      string `json:"at,omitempty"`
	Model   string `json:"model,omitempty"`
	Text    string `json:"text,omitempty"`
	Err     string `json:"err,omitempty"`
	Summary string `json:"summary,omitempty"`
	Prompt  string `json:"prompt,omitempty"`
}

func (r AiRunResult) Failed() bool {
	return strings.TrimSpace(r.Err) != ""
}

type AiSkillState struct {
	Prompt       string        `json:"prompt,omitempty"`
	ScheduleOn   bool          `json:"scheduleOn,omitempty"`
	ScheduleTime string        `json:"scheduleTime,omitempty"`
	LastRunDate  string        `json:"lastRunDate,omitempty"`
	CompID       string        `json:"compId,omitempty"`
	CompName     string        `json:"compName,omitempty"`
	Input        string        `json:"input,omitempty"`
	Results      []AiRunResult `json:"results,omitempty"`
}

type AiStore struct {
	mu      sync.Mutex
	kv      AiKV
	version *ui.Signal[int]
	post    func(func())
	running map[string]bool
}

func NewAiStore(kv AiKV) *AiStore {
	if kv == nil {
		kv = newAiMemoryKV()
	}
	return &AiStore{
		kv:      kv,
		version: ui.NewSignal(0),
		running: map[string]bool{},
	}
}

func (s *AiStore) Version() *ui.Signal[int] {
	return s.version
}

func (s *AiStore) Attach(c *ui.Context) {
	if c == nil {
		return
	}
	s.mu.Lock()
	s.post = func(fn func()) { c.Post(fn) }
	s.mu.Unlock()
}

func (s *AiStore) Touch() {
	s.version.Update(func(v int) int { return v + 1 })
}

func (s *AiStore) notify() {
	s.mu.Lock()
	post := s.post
	s.mu.Unlock()
	if post == nil {
		return
	}
	post(s.Touch)
}

func (s *AiStore) AiConfig() (data.AiConfig, bool) {
	raw, ok := s.kv.Get(AiConfigKey)
	if !ok || strings.TrimSpace(raw) == "" {
		return data.AiConfig{}, false
	}
	var cfg data.AiConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return data.AiConfig{}, false
	}
	return cfg, cfg.Ready()
}

func (s *AiStore) SetAiConfig(cfg data.AiConfig) error {
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.Model = strings.TrimSpace(cfg.Model)
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.kv.Set(AiConfigKey, string(raw))
}

func aiEmptySkillState() AiSkillState {
	return AiSkillState{ScheduleTime: DefaultScheduleTime, Results: []AiRunResult{}}
}

func aiNormalizeSkillState(st AiSkillState) AiSkillState {
	out := st
	out.ScheduleTime = strings.TrimSpace(out.ScheduleTime)
	if !AiValidScheduleTime(out.ScheduleTime) {
		out.ScheduleTime = DefaultScheduleTime
	}
	if len(out.Results) > AiResultLimit {
		out.Results = out.Results[:AiResultLimit]
	}
	if out.Results == nil {
		out.Results = []AiRunResult{}
	}
	return out
}

func (s *AiStore) SkillState(id string) AiSkillState {
	raw, ok := s.kv.Get(AiSkillKeyPrefix + id)
	if !ok || strings.TrimSpace(raw) == "" {
		return aiEmptySkillState()
	}
	var st AiSkillState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return aiEmptySkillState()
	}
	return aiNormalizeSkillState(st)
}

func (s *AiStore) SaveSkillState(id string, st AiSkillState) error {
	raw, err := json.Marshal(aiNormalizeSkillState(st))
	if err != nil {
		return err
	}
	return s.kv.Set(AiSkillKeyPrefix+id, string(raw))
}

func (s *AiStore) RecordResult(id string, result AiRunResult) AiSkillState {
	st := s.SkillState(id)
	results := make([]AiRunResult, 0, AiResultLimit)
	results = append(results, result)
	for _, item := range st.Results {
		if len(results) >= AiResultLimit {
			break
		}
		results = append(results, item)
	}
	st.Results = results
	if len(result.At) >= len(AiDateLayout) {
		st.LastRunDate = result.At[:len(AiDateLayout)]
	}
	_ = s.SaveSkillState(id, st)
	return st
}

func AiSkillByID(id string) (data.AiSkill, bool) {
	for _, skill := range data.AiSkills {
		if skill.ID == id {
			return skill, true
		}
	}
	return data.AiSkill{}, false
}

func AiValidScheduleTime(text string) bool {
	trimmed := strings.TrimSpace(text)
	if len(trimmed) != len(AiScheduleLayout) {
		return false
	}
	_, err := time.Parse(AiScheduleLayout, trimmed)
	return err == nil
}

func aiMinutesOfDay(text string) (int, bool) {
	if !AiValidScheduleTime(text) {
		return 0, false
	}
	parsed, err := time.Parse(AiScheduleLayout, strings.TrimSpace(text))
	if err != nil {
		return 0, false
	}
	return parsed.Hour()*60 + parsed.Minute(), true
}

func AiScheduleMinutes(now time.Time) int {
	return now.Hour()*60 + now.Minute()
}

func DueSkills(now time.Time, states map[string]AiSkillState) []string {
	ids := make([]string, 0, len(states))
	for id := range states {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	today := now.Format(AiDateLayout)
	current := AiScheduleMinutes(now)
	due := make([]string, 0, len(ids))
	for _, id := range ids {
		st := states[id]
		if !st.ScheduleOn {
			continue
		}
		scheduled, ok := aiMinutesOfDay(st.ScheduleTime)
		if !ok {
			scheduled, _ = aiMinutesOfDay(DefaultScheduleTime)
		}
		if current < scheduled {
			continue
		}
		if st.LastRunDate == today {
			continue
		}
		due = append(due, id)
	}
	return due
}

func (s *AiStore) DueSkillsNow(now time.Time) []string {
	states := make(map[string]AiSkillState, len(data.AiSkills))
	for _, skill := range data.AiSkills {
		states[skill.ID] = s.SkillState(skill.ID)
	}
	return DueSkills(now, states)
}

func AiSkillInput(skill data.AiSkill, st AiSkillState) data.AiInput {
	input := data.AiInput{SkillID: skill.ID}
	switch skill.ID {
	case data.AiSkillEquipPlan, data.AiSkillHexPlan, data.AiSkillPacing:
		input.CompID = st.CompID
		input.CompName = st.CompName
	case data.AiSkillReverseComp:
		input.HandText = st.Input
	case data.AiSkillReview:
		input.ReviewText = st.Input
	}
	return input
}

func AiResultSummary(text string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if utf8.RuneCountInString(trimmed) > aiSummaryRunes {
			return string([]rune(trimmed)[:aiSummaryRunes]) + "…"
		}
		return trimmed
	}
	return ""
}

func RunAiSkill(ctx context.Context, store *AiStore, skill data.AiSkill, input data.AiInput, prompt string) AiRunResult {
	if input.SkillID == "" {
		input.SkillID = skill.ID
	}
	text := strings.TrimSpace(prompt)
	if text == "" {
		text = skill.Prompt
	}
	result := AiRunResult{At: time.Now().Format(AiStampLayout), Prompt: text}
	cfg, ok := store.AiConfig()
	if !ok {
		result.Err = AiNoConfigMessage
		return result
	}
	result.Model = cfg.Model
	dataText, err := data.BuildAiContext(ctx, input)
	if err != nil {
		dataText = ""
	}
	messages := []data.AiChatMessage{
		{Role: aiRoleSystem, Content: AiSystemPrompt},
		{Role: aiRoleUser, Content: text + AiDataNote + dataText},
	}
	answer, err := data.RunAiChat(ctx, cfg, messages)
	if err != nil {
		result.Err = err.Error()
	} else {
		result.Text = answer
		result.Summary = AiResultSummary(answer)
	}
	store.RecordResult(skill.ID, result)
	store.notify()
	return result
}

func (s *AiStore) begin(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running[id] {
		return false
	}
	s.running[id] = true
	return true
}

func (s *AiStore) end(id string) {
	s.mu.Lock()
	delete(s.running, id)
	s.mu.Unlock()
}

func (s *AiStore) ScheduleTick(ctx context.Context, now time.Time) {
	for _, id := range s.DueSkillsNow(now) {
		skill, ok := AiSkillByID(id)
		if !ok {
			continue
		}
		if !s.begin(id) {
			continue
		}
		state := s.SkillState(id)
		RunAiSkill(ctx, s, skill, AiSkillInput(skill, state), state.Prompt)
		s.end(id)
	}
}

func (s *AiStore) StartScheduler() {
	go func() {
		ticker := time.NewTicker(aiSchedulerInterval)
		defer ticker.Stop()
		for range ticker.C {
			s.ScheduleTick(context.Background(), time.Now())
		}
	}()
}
