package games

import (
	"nbarecap/internal/ui/styles"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func buildCommonInfoGameHeader(m appModel) string {
	homeTricode := m.choice.homeAbbr
	awayTricode := m.choice.awayAbbr
	homePts := m.choice.homePts
	awayPts := m.choice.awayPts

	away := styles.CreateBigTeamBadgeStyle(awayTricode).Render(awayTricode)
	home := styles.CreateBigTeamBadgeStyle(homeTricode).Render(homeTricode)

	var scoreText string
	if awayPts != nil && homePts != nil {
		scoreText = strconv.Itoa(*awayPts) + "  —  " + strconv.Itoa(*homePts)
	} else {
		scoreText = "-  —  -"
	}
	score := styles.BoxScoreHeaderScoreStyle.Render(scoreText)

	scoreHeader := styles.BoxScoreHeaderRowStyle.Render(
		lipgloss.JoinHorizontal(lipgloss.Center, away, "  ", score, "  ", home),
	)

	statusText := preGameStatus
	if homePts != nil && awayPts != nil && *homePts != *awayPts {
		statusText = "FINAL"
	}

	statusHeader := styles.BoxScoreHeaderStatusPillStyle.Render(strings.ToUpper(statusText))

	dateHeader := styles.BoxScoreHeaderDateStyle.Render(m.date.Format(dateFormat))
	return lipgloss.JoinVertical(lipgloss.Center, scoreHeader, statusHeader, dateHeader)
}
