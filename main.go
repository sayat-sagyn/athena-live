package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- APPLICATION SCREENS ---
type sessionState int

const (
	stateThemeSelect     sessionState = iota
	stateThemeSavePrompt              // First, select a theme
	stateSportSelect                  // Next, select the sport to watch
	stateMatchFind                    // Then, enter the desired match
	stateModeSelect                   // Finally, select the mode with a save option
	stateLiveStats                    // Mode 1: Score and stats
	stateLiveText                     // Mode 2: Live text with commentary
)

// --- THEME STRUCTURE ---
type Theme struct {
	Name      string
	Primary   lipgloss.Style
	Secondary lipgloss.Style
	Accent    lipgloss.Style
	Muted     lipgloss.Style
	BoxBorder lipgloss.Style
	White     lipgloss.Style
}

var themes = map[string]Theme{
	"gothic": {
		Name:      "Dark Gothic",
		Primary:   lipgloss.NewStyle().Foreground(lipgloss.Color("#8A2BE2")).Bold(true),
		Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color("#E0E0E0")),
		Accent:    lipgloss.NewStyle().Foreground(lipgloss.Color("#FF4500")),
		Muted:     lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")),
		BoxBorder: lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#444444")).Padding(1, 2),
		White:     lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")),
	},
	"nordic": {
		Name:      "Nordic Frost",
		Primary:   lipgloss.NewStyle().Foreground(lipgloss.Color("#88C0D0")).Bold(true),
		Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color("#ECEFF4")),
		Accent:    lipgloss.NewStyle().Foreground(lipgloss.Color("#A3BE8C")),
		Muted:     lipgloss.NewStyle().Foreground(lipgloss.Color("#4C566A")),
		BoxBorder: lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#4C566A")).Padding(1, 2),
		White:     lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")),
	},
	"cyberpunk": {
		Name:      "Cyberpunk Neon",
		Primary:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FF007F")).Bold(true),
		Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color("#00F0FF")),
		Accent:    lipgloss.NewStyle().Foreground(lipgloss.Color("#39FF14")),
		Muted:     lipgloss.NewStyle().Foreground(lipgloss.Color("#550055")),
		BoxBorder: lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#00F0FF")).Padding(1, 2),
		White:     lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")),
	},
}

var themeKeys = []string{"gothic", "nordic", "cyberpunk"}

// --- DATA STRUCTURES FOR EACH SPORT ---
type eFetchClass struct {
	TeamA struct {
		Name string `json:"name"`
		Rank int    `json:"rank"`
	} `json:"team1"`
	TeamB struct {
		Name string `json:"name"`
		Rank int    `json:"rank"`
	} `json:"team2"`
	Tournament struct {
		Name string `json:"name"`
	} `json:"tournament"`
	Map []struct {
		MapName string `json:"map_name"`
		Status  string `json:"status"`
		Loser   struct {
			Team struct {
				ID int `json:"id"`
			} `json:"team"`
		} `json:"loser_team_clan"`
		Winner struct {
			Team struct {
				ID int `json:"id"`
			} `json:"team"`
		} `json:"winner_team_clan"`
	} `json:"games"`
	CurrentMapName string
	Status         string    `json:"status"`
	MatchDate      time.Time `json:"start_date"`
	ScoreA         int       `json:"team1_score"`
	ScoreB         int       `json:"team2_score"`
	BoNumber       int       `json:"bo_type"`
	SaveThisMatch  string
}

type LiveSourceClass struct {
	EventInfo []struct {
		AllScores [][]struct {
			Serve      int    `json:"serve"`
			LiveScoreA string `json:"c1"`
			LiveScoreB string `json:"c2"`
		} `json:"scores"`
	} `json:"liveEventInfos"`
}

// We need it like this
type LiveSourceSrchClass struct {
	Id      int    `json:"id"`
	Level   int    `json:"level"`
	Team1Id int    `json:"team1Id"`
	Team2Id int    `json:"team2Id"`
	Team1   string `json:"team1"`
	//Team1M string
	//Team1S string
	Team2 string `json:"team2"`
	//Team2M string
	//Team2S string
	Place    string `json:"place"`
	Priority int    `json:"-"`
}

// And we also need it like this, ok ok
type AuxSrcESportsClass struct {
	Games []struct {
		Slug        string `json:"slug"`
		Bet_Updates struct {
			Team_1 struct {
				Name string `json:"name"`
			} `json:"team_1"`
			Team_2 struct {
				Name string `json:"name"`
			} `json:"team_2"`
		} `json:"bet_updates"`
		Priority int `json:"-"`
	} `json:"data"`
}

// --- GLOBAL VARIABLES ---
var eFetch eFetchClass
var LiveScoreMain LiveSourceClass
var FormattedDate string
var LiveScoreA string
var LiveScoreB string
var matchPrompt string
var findMatchWarning string
var resolvedTeams []string
var resolvedTeamA string
var resolvedTeamB string
var savedMatches []string
var allMaps []string

// --- STATE MODEL ---
type model struct {
	state           sessionState
	themeCursor     int
	input           textinput.Model
	currentTheme    string
	currentSport    string
	saveChoiceInput string // Buffer for y/n command through Enter button
	modeCursor      int
	commentaryLog   []string
	matchSlug       string
	matchID         int
}

type (
	tickMsg          time.Time
	newCommentaryMsg string
)

func initialModel() model {
	ti := textinput.New()
	ti.CharLimit = 64
	ti.Width = 30

	return model{
		state:         stateThemeSelect,
		themeCursor:   0,
		input:         ti,
		currentTheme:  "gothic",
		modeCursor:    0,
		commentaryLog: []string{},
	}
}

func (m model) getTheme() Theme {
	if t, ok := themes[m.currentTheme]; ok {
		return t
	}
	return themes["gothic"]
}

func (m model) Init() tea.Cmd {
	return nil
}

// --- DATA FETCHING & PARSING ---
func simpleQuery(placed_url string, placed_fetch any) {

	client := &http.Client{Timeout: 20 * time.Second}

	req, err := http.NewRequest("GET", placed_url, nil)
	if err != nil {
		logDebug("request error:" + err.Error())
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")

	resp, err := client.Do(req)
	if err != nil {
		logDebug("response error:" + err.Error())
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logDebug(fmt.Sprintf("HTTP %d для %s", resp.StatusCode, placed_url))
		return
	}

	if err := json.NewDecoder(resp.Body).Decode(placed_fetch); err != nil {
		logDebug("decode error:" + err.Error())
	}

}

func hardQuery(placedUrl string, target *[]LiveSourceSrchClass) {

	client := &http.Client{Timeout: 20 * time.Second}

	req, err := http.NewRequest("GET", placedUrl, nil)
	if err != nil {
		logDebug("hardQuery request error:" + err.Error())
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")

	resp, err := client.Do(req)
	if err != nil {
		logDebug("hardQuery response error:" + err.Error())
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logDebug(fmt.Sprintf("HTTP %d для %s", resp.StatusCode, placedUrl))
		return
	}

	dec := json.NewDecoder(resp.Body)
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if key, ok := tok.(string); ok && key == "events" {
			_, _ = dec.Token()
			for dec.More() {
				var item LiveSourceSrchClass
				if err := dec.Decode(&item); err == nil && item.Level == 1 {
					*target = append(*target, item)
				}
			}
			break
		}
	}

}

func (m model) urlFinder(slug *string, id *int) {

	inputFormatter()

	*slug = ""
	*id = 0

	const LiveSourceMarket = LiveSourceMarketURL
	const AuxSourceCS2 = AuxSourceCS2URL

	var AuxSrcESports AuxSrcESportsClass
	var LiveSourceList []LiveSourceSrchClass

	hardQuery(LiveSourceMarket, &LiveSourceList)

	switch m.currentSport {
	case "cs2":
		simpleQuery(AuxSourceCS2, &AuxSrcESports)
		FindSlugAndId(&AuxSrcESports, LiveSourceList, slug, id)
	}
}

func (m model) fetchMatch() {
	_ = os.WriteFile("debug.log", []byte{}, 0644)
	eFetch = eFetchClass{}
	LiveScoreMain = LiveSourceClass{}

	logDebug(fmt.Sprintf("HTTP для %d , %s , %s", m.matchID, resolvedTeamA, resolvedTeamB))

	if m.matchSlug == "" || m.matchID == 0 {
		logDebug(fmt.Sprintf("fetchMatch отмена: teamA=%q, teamB=%q, slug=%q, id=%d", resolvedTeamA, resolvedTeamB, m.matchSlug, m.matchID))
		return
	}

	StatLink := fmt.Sprintf(AuxSourceMatchFmt, m.matchSlug)
	LiveLink := fmt.Sprintf(LiveSourceEventFmt, m.matchID)

	simpleQuery(StatLink, &eFetch)
	simpleQuery(LiveLink, &LiveScoreMain)

	dataFormatter()

}

func logDebug(msg string) {
	f, err := os.OpenFile("debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintln(f, msg)
}

func dataFormatter() {
	// Map name formatter for CS2
	for i := range eFetch.Map {
		switch eFetch.Map[i].MapName {
		case "de_ancient":
			eFetch.Map[i].MapName = "Ancient"
		case "de_mirage":
			eFetch.Map[i].MapName = "Mirage"
		case "de_nuke":
			eFetch.Map[i].MapName = "Nuke"
		case "de_dust2":
			eFetch.Map[i].MapName = "Dust 2"
		case "de_cache":
			eFetch.Map[i].MapName = "Cache"
		case "de_anubis":
			eFetch.Map[i].MapName = "Anubis"
		case "de_inferno":
			eFetch.Map[i].MapName = "Inferno"
		}
		switch eFetch.Map[i].Status {
		case "current":
			eFetch.CurrentMapName = eFetch.Map[i].MapName
		case "upcoming":
			eFetch.CurrentMapName = eFetch.Map[i].MapName
		}
	}

	// Live score formatter
	if len(LiveScoreMain.EventInfo) > 0 && len(LiveScoreMain.EventInfo[0].AllScores) > 1 {
		for i := range LiveScoreMain.EventInfo[0].AllScores[1] {
			if LiveScoreMain.EventInfo[0].AllScores[1][i].Serve > 0 {
				LiveScoreA = LiveScoreMain.EventInfo[0].AllScores[1][i].LiveScoreA
				LiveScoreB = LiveScoreMain.EventInfo[0].AllScores[1][i].LiveScoreB
			}
		}
	}

	if eFetch.Map != nil {
		allMaps = make([]string, len(eFetch.Map))
		for i := range eFetch.Map {
			allMaps[i] = eFetch.Map[i].MapName
		}
		slices.Reverse(allMaps)
	}

	// Ready to go formatted match start time
	FormattedDate = eFetch.MatchDate.Local().Format("Start time: 15:04 (January 2)")

}

func inputFormatter() {
	resolvedTeamA = ""
	resolvedTeamB = ""
	resolvedTeams = nil
	matchPrompt = strings.ToLower(matchPrompt)

	seps := []string{" против ", " vs. ", " vs ", " v ", " п ", " - ", " — ", " – ", " / ", " | ", " : ",
		" x ", " х ", " @ ", "—", "–", "/", "|", ":", "-"}

	clanTags := []string{"team ", "club ", "clan ", "esports ", "gaming ",
		" esports", " e-sports", " gaming", " team", " clan", " club", " squad",
		"тим ", "клуб ", "клан ", "еспортс ", "гейминг ", "гемминг ",
		" тим", " клуб", " клан", " еспортс", " гейминг", " гемминг", " сквад"}

	if len(matchPrompt) > 4 {
		for _, s := range seps {
			if strings.Contains(matchPrompt, s) {
				resolvedTeams = strings.SplitN(matchPrompt, s, 2)
				resolvedTeamA = resolvedTeams[0]
				resolvedTeamB = resolvedTeams[1]
				break
			}
		}
	}

	// Fallback split by whitespace if no separator was matched
	if resolvedTeamA == "" && resolvedTeamB == "" {
		words := strings.Fields(matchPrompt)
		for i := 1; i < len(words); i++ {
			left := strings.Join(words[:i], " ")
			right := strings.Join(words[i:], " ")
			if _, ok1 := teamAliases[left]; ok1 {
				if _, ok2 := teamAliases[right]; ok2 {
					resolvedTeamA = left
					resolvedTeamB = right
					break
				}
			}
		}
		if resolvedTeamA == "" && len(words) >= 2 {
			resolvedTeamA = words[0]
			resolvedTeamB = strings.Join(words[1:], " ")
		}
	}

	// Resolve team aliases
	for k, v := range teamAliases {
		if resolvedTeamA == k {
			resolvedTeamA = v
		}
		if resolvedTeamB == k {
			resolvedTeamB = v
		}
	}

	for _, ct := range clanTags {
		if strings.Contains(resolvedTeamA, ct) {
			resolvedTeamA = strings.ReplaceAll(resolvedTeamA, ct, "")
		}
		if strings.Contains(resolvedTeamB, ct) {
			resolvedTeamB = strings.ReplaceAll(resolvedTeamB, ct, "")
		}
	}

	resolvedTeamA = strings.TrimSpace(resolvedTeamA)
	resolvedTeamB = strings.TrimSpace(resolvedTeamB)

}

// --- UPDATE (EVENT & LOGIC) ---
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		// Global exit on Ctrl+C or ESC
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.state {

		// 1. Theme selection with arrow keys
		case stateThemeSelect:
			switch msg.String() {
			case "up", "k":
				if m.themeCursor > 0 {
					m.themeCursor--
				}
			case "down", "j":
				if m.themeCursor < len(themeKeys)-1 {
					m.themeCursor++
				}
			case "enter":
				m.currentTheme = themeKeys[m.themeCursor]
				m.state = stateThemeSavePrompt
				m.saveChoiceInput = "" // Reset buffer
				m.input.Reset()
				m.input.Focus()
				return m, textinput.Blink
			}

		// 2. Prompt to save theme choice (y/n via Enter)
		case stateThemeSavePrompt:
			if msg.String() == "enter" {
				val := strings.TrimSpace(strings.ToLower(m.input.Value()))
				if val == "y" {
					// Here place future save choice file
				}
				m.input.Blur()
				m.state = stateSportSelect
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd

		// 3. Discipline selection (unified cursor: 0..5 left, 10..14 esports, 30..33 recent matches)
		case stateSportSelect:
			// Fix cursor movement within the active list
			minCursor, maxCursor := 0, 5
			if m.modeCursor >= 10 && m.modeCursor <= 14 {
				minCursor, maxCursor = 10, 14
			} else if m.modeCursor >= 30 && m.modeCursor <= 33 {
				minCursor, maxCursor = 30, 33
			}

			switch msg.String() {
			case "up", "k":
				if m.modeCursor > minCursor {
					m.modeCursor--
				}
			case "down", "j":
				if m.modeCursor < maxCursor {
					m.modeCursor++
				}
			case "enter":
				switch m.modeCursor {
				// Left side of choices
				case 0:
					m.modeCursor = 10
					return m, nil
				case 1:
					m.currentSport = "football"
				case 2:
					m.currentSport = "hockey"
				case 3:
					m.currentSport = "tennis"
				case 4:
					m.currentSport = "ufc"
				case 5:
					m.modeCursor = 30
					return m, nil

				// Right side of choices: Cybersport (10-14)
				case 10:
					m.currentSport = "cs2"
				case 11:
					m.currentSport = "dota2"
				case 12:
					m.currentSport = "valorant"
				case 13:
					m.currentSport = "lol"
				case 14:
					m.modeCursor = 0
					return m, nil

				// Right side of choices: Last Games (30-33)
				case 30, 31, 32:
					// This one is for future
					m.modeCursor = 0
					m.state = stateModeSelect
					return m, nil
				case 33:
					m.modeCursor = 5
					return m, nil
				}

				m.modeCursor = 0
				m.state = stateMatchFind
				m.input.Reset()
				m.input.Focus()
				return m, textinput.Blink
			}

		// 4. Match search
		case stateMatchFind:
			if msg.String() == "enter" {
				matchPrompt = m.input.Value()
				if strings.Contains(matchPrompt, " ") {
					m.modeCursor = 0
					m.state = stateModeSelect
					findMatchWarning = ""
					return m, nil
				} else {
					findMatchWarning = "  Please separate team names with at least one 'space' button"
				}
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd

		// 5. Work-mode selection
		case stateModeSelect:
			switch msg.String() {
			case "up", "k", "down", "j":
				if m.modeCursor == 0 {
					m.modeCursor = 1
				} else {
					m.modeCursor = 0
				}
			case "enter":
				if m.modeCursor == 0 {
					m.urlFinder(&m.matchSlug, &m.matchID)
					m.fetchMatch()
					m.state = stateLiveStats
					return m, tickCmd()
				} else {
					m.state = stateLiveText
					return m, tea.Batch(tickCmd(), simulateAiStream())
				}
			}

		// 6. Live broadcast modes (exit on q or esc)
		case stateLiveStats, stateLiveText:
			if msg.String() == "q" || msg.String() == "esc" {
				return m, tea.Quit
			}
		}

	case tickMsg:
		if m.state == stateLiveStats {
			m.fetchMatch()
			return m, tickCmd()
		}
		if m.state == stateLiveText {
			return m, tea.Batch(tickCmd(), simulateAiStream())
		}

	case newCommentaryMsg:
		if m.state == stateLiveText {
			m.commentaryLog = append(m.commentaryLog, string(msg))
			if len(m.commentaryLog) > 6 {
				m.commentaryLog = m.commentaryLog[1:]
			}
		}
	}

	if m.state == stateThemeSavePrompt {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

// --- VIEW (UI RENDERING) ---
func (m model) View() string {
	var s strings.Builder
	t := m.getTheme()

	// Styled data item variables
	coloredTeamAName := t.Primary.Render(eFetch.TeamA.Name)
	coloredTeamBName := t.Primary.Render(eFetch.TeamB.Name)
	coloredScoreA := t.White.Render(fmt.Sprintf("%d", eFetch.ScoreA))
	coloredScoreB := t.White.Render(fmt.Sprintf("%d", eFetch.ScoreB))
	coloredCurrentMapName := t.Primary.Render(eFetch.CurrentMapName)

	// Header
	s.WriteString(t.Primary.Render("  ▲ ATHENA // LIVE MATCH MONITOR") + "\n")
	s.WriteString(t.Muted.Render("  ---------------------------------------------") + "\n\n")

	switch m.state {

	// Render theme selection
	case stateThemeSelect:
		s.WriteString(t.Secondary.Render("  SELECT INTERFACE THEME:") + "\n\n")
		for i, key := range themeKeys {
			th := themes[key]
			cursor := "  "
			style := th.Secondary
			if i == m.themeCursor {
				cursor = "> "
				style = th.Primary
			}
			s.WriteString(fmt.Sprintf("  %s[%s] %s\n", cursor, key, style.Render(th.Name)))
		}
		s.WriteString("\n" + t.Muted.Render("  [↑/↓] Navigate  |  [Enter] Select"))

		// Rendering a question of a theme save choice
	case stateThemeSavePrompt:
		s.WriteString(t.Secondary.Render(fmt.Sprintf("  Selected theme: %s\n", t.Name)))
		s.WriteString(t.Secondary.Render("  Save choice to config? (y/n): "))
		s.WriteString(m.input.View() + "\n\n")
		s.WriteString(t.Muted.Render("  [Type a letter and press Enter to continue]"))

		// Render sport type choice (Left-Right by lipgloss.JoinHorizontal)
	case stateSportSelect:
		s.WriteString(t.Secondary.Render("  SELECT SPORTS TYPE TO WATCH:") + "\n\n")
		sportsType := []string{
			"1. Esports",
			"2. Football",
			"3. Hockey",
			"4. Tennis",
			"5. UFC",
			"6. Recent watched matches",
		}
		eSportsType := []string{
			"A. CS2",
			"B. Dota2",
			"C. Valorant",
			"D. LoL",
			"Back",
		}
		lastMatchesType := []string{
			"1. Match 1",
			"2. Match 2",
			"3. Match 3",
			"Back",
		}

		// Build left column (0..5)
		var leftBuf strings.Builder
		for i, mode := range sportsType {
			cursor := "  "
			style := t.Secondary
			if i == m.modeCursor || (i == 0 && m.modeCursor >= 10 && m.modeCursor <= 14) || (i == 5 && m.modeCursor >= 30 && m.modeCursor <= 33) {
				cursor = "> "
				style = t.Primary.Bold(true)
			}
			leftBuf.WriteString(fmt.Sprintf("  %s%s\n", cursor, style.Render(mode)))
		}
		leftCol := leftBuf.String()

		// Build right column depending on active cursor range
		var rightBuf strings.Builder
		rightStyle := lipgloss.NewStyle()
		if m.modeCursor >= 10 && m.modeCursor <= 14 {
			for i, mode := range eSportsType {
				cursor := "  "
				style := t.Secondary
				if 10+i == m.modeCursor {
					cursor = "> "
					style = t.Primary.Bold(true)
				}
				rightBuf.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(mode)))
			}
		} else if m.modeCursor >= 30 && m.modeCursor <= 33 {
			// Align with the 6th item in the left list
			rightStyle = rightStyle.PaddingTop(5)
			for i, mode := range lastMatchesType {
				cursor := "  "
				style := t.Secondary
				if 30+i == m.modeCursor {
					cursor = "> "
					style = t.Primary.Bold(true)
				}
				rightBuf.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(mode)))
			}
		}
		rightCol := rightStyle.Render(rightBuf.String())

		s.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, leftCol, "   ", rightCol))
		s.WriteString("\n" + t.Muted.Render("  [↑/↓] Navigate  |  [Enter] Select"))

	// Render match search
	case stateMatchFind:
		s.WriteString(t.Secondary.Render("  PROMPT MATCH:") + "\n\n")
		s.WriteString(t.Secondary.Render("  Example: Navi vs Vitality") + "\n\n")
		s.WriteString("  " + m.input.View() + "\n\n")
		s.WriteString(t.Secondary.Render(findMatchWarning) + "\n\n")
		s.WriteString(t.Muted.Render("  [Enter] Confirm"))

	// Render mode selection
	case stateModeSelect:
		s.WriteString(t.Secondary.Render("  SELECT MODE:") + "\n\n")
		modes := []string{
			"1. Listen Mode (Tracking scores, rounds, and stats)",
			"2. Live-Text Mode (AI commentary stream)",
		}
		for i, mode := range modes {
			cursor := "  "
			style := t.Secondary
			if i == m.modeCursor {
				cursor = "> "
				style = t.Primary.Bold(true)
			}
			s.WriteString(fmt.Sprintf("  %s%s\n", cursor, style.Render(mode)))
		}
		s.WriteString("\n" + t.Muted.Render("  [↑/↓] Select mode  |  [Enter] Launch"))

		// Render LiveStats mode
	case stateLiveStats:
		bold := lipgloss.NewStyle().Bold(true)

		lines := []string{
			FormattedDate,
			"",
			fmt.Sprintf("%s vs %s [%s] BO%d", bold.Render(coloredTeamAName), bold.Render(coloredTeamBName), eFetch.Tournament.Name, eFetch.BoNumber),
			"",
			fmt.Sprintf("Status: %s", eFetch.Status),
			fmt.Sprintf("Score: %s : %s", bold.Render(coloredScoreA), bold.Render(coloredScoreB)),
			fmt.Sprintf("Maps: %s", strings.Join(allMaps, " → ")),
			"",
			fmt.Sprintf("Current map score (%s): %s (CT) : %s (T)", coloredCurrentMapName, LiveScoreA, LiveScoreB),
		}

		box := strings.Join(lines, "\n")
		s.WriteString(t.BoxBorder.Render(box) + "\n\n")
		s.WriteString(t.Muted.Render("  [q / Esc] Quit"))

		// Render LiveText mode
	case stateLiveText:
		box := fmt.Sprintf("Match: NAVI vs Spirit (Live-Text Stream)\nSCORE: %d : %d")
		s.WriteString(t.BoxBorder.Render(box) + "\n\n")
		s.WriteString(t.Secondary.Render("  AI LIVE COMMENTARY:") + "\n")
		for _, log := range m.commentaryLog {
			s.WriteString(t.Secondary.Render("  "+log) + "\n")
		}
		s.WriteString("\n" + t.Muted.Render("  [q / Esc] Quit"))
	}

	return s.String()
}

// --- AUXILIARY COMMANDS ---

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second*30, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func simulateAiStream() tea.Cmd {
	events := []string{
		"[21:04] donk lands a triple kill on banana!",
		"[21:08] NAVI force an eco round with pistols.",
		"[21:12] Bomb has been planted on A site.",
		"[21:16] sh1ro wins a 1v2 clutch in the smoke!",
	}
	return func() tea.Msg {
		msg := events[time.Now().Unix()%int64(len(events))]
		return newCommentaryMsg(msg)
	}
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
