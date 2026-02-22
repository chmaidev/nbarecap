package standings

import (
	"nbarecap/internal/nba"
	"nbarecap/internal/ui/styles"
	"nbarecap/pkg/nba_api/models"
	"strconv"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const standingsLoadingMsg = "\nLoading standings...\n\n(esc to go back)"

type standingsMsg struct {
	contentWest []*models.Standing
	contentEast []*models.Standing
	err         error
}

func fetchStandingsCmd(season string) tea.Cmd {
	return func() tea.Msg {
		st, err := nba.GetStandingsForSeason(season)
		if err != nil {
			return standingsMsg{err: err}
		}
		west, east := splitStandingsByConference(st)
		return standingsMsg{contentWest: west, contentEast: east}
	}
}

/*
	Returns standings by conference.

* First return value: West
* Second return value: East
*/
func splitStandingsByConference(standings []*models.Standing) ([]*models.Standing, []*models.Standing) {
	west := make([]*models.Standing, 0, len(standings)/2)
	east := make([]*models.Standing, 0, len(standings)/2)

	for _, s := range standings {
		if s.Conference == westConferenceId {
			west = append(west, s)
		} else {
			east = append(east, s)
		}
	}
	return west, east
}

func standingsToRows(standings []*models.Standing) []table.Row {
	rows := make([]table.Row, 0, len(standings)+1)
	rows = append(rows, table.Row{
		" ",
		" ",
		" ",
		" ",
		" ",
		" ",
		" ",
	})
	for i, s := range standings {
		rows = append(rows, table.Row{
			strconv.Itoa(i + 1),
			s.TeamName,
			s.Record,
			s.Home,
			s.Road,
			s.L10,
			s.StrCurrentStreak,
		})
	}
	return rows
}

func newStandingsTable(standings []*models.Standing) table.Model {
	columns := []table.Column{
		{Title: "Position", Width: 10},
		{Title: "Team", Width: 20},
		{Title: "Record", Width: 10},
		{Title: "Home", Width: 10},
		{Title: "Road", Width: 10},
		{Title: "Last 10", Width: 10},
		{Title: "Streak", Width: 10},
	}
	rows := standingsToRows(standings)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
	)

	t.SetStyles(table.Styles{
		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#E31837")).
			Padding(0, 1),

		Selected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#111111")).
			Bold(true),

		Cell: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F5F5F5")).
			Background(lipgloss.Color("#0F1A2B")).
			Padding(0, 1),
	})
	return t
}

func renderStandingsTableView(header string, footer string, m appModel) string {
	if m.currentStandings == nil {
		return lipgloss.Place(
			m.termWidth,
			m.termHeight,
			lipgloss.Center,
			lipgloss.Center,
			header+standingsLoadingMsg,
		)
	}

	tableView := styles.StandingsTableStyle.Render(m.standingsTable.View())

	return lipgloss.Place(
		m.termWidth,
		m.termHeight,
		lipgloss.Center,
		lipgloss.Center,
		header+"\n"+tableView+"\n"+footer,
	)
}
