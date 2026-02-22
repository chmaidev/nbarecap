package standings

import tea "github.com/charmbracelet/bubbletea"

func updateStandings(m appModel, msg tea.Msg) (appModel, tea.Cmd) {
	var cmd tea.Cmd
	m.standingsTable, cmd = m.standingsTable.Update(msg)

	switch msg := msg.(type) {
	case standingsMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.allStandingsWest = msg.contentWest
		m.allStandingsEast = msg.contentEast

		if m.showingWest {
			m.currentStandings = m.allStandingsWest
		} else {
			m.currentStandings = m.allStandingsEast
		}
		m.standingsTable = newStandingsTable(m.currentStandings)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "left", "right":
			m.showingWest = !m.showingWest
			if m.showingWest {
				m.currentStandings = m.allStandingsWest
			} else {
				m.currentStandings = m.allStandingsEast
			}

			if m.currentStandings != nil {
				m.standingsTable = newStandingsTable(m.currentStandings)
			}
			return m, nil
		}
	}
	return m, cmd
}
