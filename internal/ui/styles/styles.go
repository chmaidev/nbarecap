package styles

import (
	"nbarecap/internal/utils"
	"strconv"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

const (
	GoldenYellow    = "#F5C542"
	Gray            = "240"
	CoolGray        = "#E5E7EB"
	Red             = "#C8102E"
	Blue            = "#0057B8"
	DotInactiveIcon = "○"
	DotActiveIcon   = "●"
)

var TeamColors = map[string]string{
	"ATL": "196",
	"BOS": "34",
	"BKN": "245",
	"CHA": "62",
	"CHI": "196",
	"CLE": "52",
	"DAL": "25",
	"DEN": "178",
	"DET": "124",
	"GSW": "227",
	"HOU": "160",
	"IND": "220",
	"LAC": "12",
	"LAL": "93",
	"MEM": "69",
	"MIA": "161",
	"MIL": "22",
	"MIN": "27",
	"NOP": "17",
	"NYK": "208",
	"OKC": "39",
	"ORL": "27",
	"PHI": "21",
	"PHX": "129",
	"POR": "160",
	"SAC": "99",
	"SAS": "250",
	"TOR": "124",
	"UTA": "60",
	"WAS": "124",
}

var (
	/* List styling */
	GamesListHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(GoldenYellow))

	GamesListFooterStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(Gray))

	CardStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Align(lipgloss.Center)

	SelectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color(Red)).
				Bold(true)

	GameEndedStatusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E"))

	GameInProgressStatusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Bold(true)

	StatusAndArenaSeparatorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(Gray)).Render(" • ")

	ArenaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9CA3AF"))

	TableBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Blue)).
			Bold(true).
			Padding(1, 2)

	PaginationStyle = list.DefaultStyles().
			PaginationStyle.
			PaddingLeft(4).
			Foreground(lipgloss.Color("#9CA3AF"))

	/* boxScore header styling */
	BoxScoreHeaderRowStyle = lipgloss.NewStyle().
				MarginTop(1).
				MarginBottom(1)

	BoxScoreHeaderScoreStyle = lipgloss.NewStyle().
					Bold(true).
					Padding(1, 4).
					Border(lipgloss.DoubleBorder()).
					BorderForeground(lipgloss.Color(GoldenYellow)).
					Foreground(lipgloss.Color(GoldenYellow)).
					Align(lipgloss.Center)

	BoxScoreHeaderStatusPillStyle = lipgloss.NewStyle().
					Bold(true).
					Padding(0, 2).
					Border(lipgloss.RoundedBorder()).
					BorderForeground(lipgloss.Color(Gray)).
					Foreground(lipgloss.Color(CoolGray)).
					Align(lipgloss.Center)

	BoxScoreHeaderDateStyle = lipgloss.NewStyle().
				Faint(true).
				MarginTop(1)

	ManualTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	StandingsHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(GoldenYellow)).Align(lipgloss.Center)

	StandingsConferenceWestStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FF5F87")).Align(lipgloss.Center)

	StandingsConferenceEastStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#00CFFF")).Align(lipgloss.Center)

	StandingsTableStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#C4CED4")). // silver
				BorderBackground(lipgloss.Color("#1D428A")). // NBA blue
				Padding(1, 2)

	/* controls styling */
	DotActiveStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(GoldenYellow)).
			Margin(0, 1)

	DotInactiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(Gray)).
				Margin(0, 1)
)

func CreateTeamBadgeStyle(tricode string) lipgloss.Style {
	bg := TeamColors[tricode]
	bgNum, _ := strconv.Atoi(bg)

	fg := "15"
	if utils.IsLightANSI(bgNum) {
		fg = "0"
	}

	return lipgloss.NewStyle().
		Bold(true).
		Padding(0, 1).
		Background(lipgloss.Color(bg)).
		Foreground(lipgloss.Color(fg))
}

func CreateBigTeamBadgeStyle(tricode string) lipgloss.Style {
	return CreateTeamBadgeStyle(tricode).
		Padding(1, 4).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("0")).
		Align(lipgloss.Center)
}
