package standings

import (
	"fmt"
	"log"
	"nbarecap/internal/ui/styles"
	"nbarecap/pkg/nba_api/models"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	standingsHeaderMsgFormat = "STANDINGS • %s\n%s\n"
	westConferenceId         = "West"
	eastConferenceId         = "East"
)

type appModel struct {
	/* standingsTable data */
	season           string
	allStandingsWest []*models.Standing
	allStandingsEast []*models.Standing
	currentStandings []*models.Standing
	standingsTable   table.Model
	showingWest      bool

	/* Viewport params */
	termWidth  int
	termHeight int

	/* State */
	err error
}

func (m appModel) Init() tea.Cmd {
	return fetchStandingsCmd(m.season)
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.termWidth, m.termHeight = msg.Width, msg.Height
		m.standingsTable.SetWidth(msg.Width)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return updateStandings(m, msg)
}

func (m appModel) View() string {
	if m.err != nil {
		return "Error: " + m.err.Error()
	}

	var header string
	var footer string
	var styledConference string

	if m.showingWest {
		styledConference = styles.StandingsConferenceWestStyle.Render(westConferenceId)
	} else {
		styledConference = styles.StandingsConferenceEastStyle.Render(eastConferenceId)
	}

	header = styles.StandingsHeaderStyle.Render(
		fmt.Sprintf(standingsHeaderMsgFormat, m.season, styledConference),
	)

	return renderStandingsTableView(header, footer, m)
}

func StartUi(season string) {
	f, err := tea.LogToFile("tea.log", "debug")
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	defer f.Close()

	m := appModel{
		season:      season,
		showingWest: true,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
