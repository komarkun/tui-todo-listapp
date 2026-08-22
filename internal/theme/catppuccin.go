package theme

import "github.com/charmbracelet/lipgloss"

const (
	Rosewater = "#F5E0DC"
	Flamingo  = "#F2CDCD"
	Pink      = "#F5C2E7"
	Mauve     = "#CBA6F7"
	Red       = "#F38BA8"
	Peach     = "#FAB387"
	Yellow    = "#F9E2AF"
	Green     = "#A6E3A1"
	Teal      = "#94E2D5"
	Sky       = "#89DCEB"
	Sapphire  = "#74C7EC"
	Blue      = "#89B4FA"
	Lavender  = "#B4BEFE"
	Text      = "#CDD6F4"
	Subtext1  = "#BAC2DE"
	Subtext0  = "#A6ADC8"
	Overlay2  = "#9399B2"
	Overlay1  = "#7F849C"
	Overlay0  = "#6C7086"
	Surface2  = "#585B70"
	Surface1  = "#45475A"
	Surface0  = "#313244"
	Base      = "#1E1E2E"
	Mantle    = "#181825"
	Crust     = "#11111B"
)

var (
	BaseStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color(Text)).Background(lipgloss.Color(Crust))
	Faint       = lipgloss.NewStyle().Faint(true).Foreground(lipgloss.Color(Subtext0)).Background(lipgloss.Color(Crust))
	Panel       = lipgloss.NewStyle().Foreground(lipgloss.Color(Subtext1)).Background(lipgloss.Color(Mantle))
	Muted       = lipgloss.NewStyle().Foreground(lipgloss.Color(Subtext0)).Background(lipgloss.Color(Crust))
	EmptyTitle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Mauve)).Background(lipgloss.Color(Crust))
	Header      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Rosewater)).Background(lipgloss.Color(Mantle))
	NormalBadge = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Crust)).Background(lipgloss.Color(Sapphire)).Padding(0, 1).MarginLeft(1)
	InsertBadge = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Crust)).Background(lipgloss.Color(Peach)).Padding(0, 1).MarginLeft(1)
	Selected    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Rosewater)).Background(lipgloss.Color(Surface1))
	Done        = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Green))
	Open        = lipgloss.NewStyle().Foreground(lipgloss.Color(Sky))
	Error       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Red)).Background(lipgloss.Color(Mantle))
	Column      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Lavender)).Background(lipgloss.Color(Surface0)).Border(lipgloss.NormalBorder(), false, false, true, false).BorderForeground(lipgloss.Color(Overlay0))
	Input       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Peach)).Background(lipgloss.Color(Surface0)).Padding(0, 1)

	// StatsBadge shows the completion count in the header (e.g. "3/8 done").
	StatsBadge = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Teal)).Background(lipgloss.Color(Surface0)).Padding(0, 1).MarginLeft(1)

	// Help hint segments, grouped by semantic weight. Each pair (key+desc) is
	// rendered together as one contiguous styled phrase so width-truncation
	// and substring checks never split across an ANSI boundary. All share a
	// Mantle background so the footer bar reads as one solid panel even
	// though every segment carries its own reset code.
	HintNeutral  = lipgloss.NewStyle().Foreground(lipgloss.Color(Overlay1)).Background(lipgloss.Color(Mantle))
	HintPositive = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Green)).Background(lipgloss.Color(Mantle))
	HintNav      = lipgloss.NewStyle().Foreground(lipgloss.Color(Sapphire)).Background(lipgloss.Color(Mantle))
	HintFocus    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(Mauve)).Background(lipgloss.Color(Mantle))
	HintDanger   = lipgloss.NewStyle().Foreground(lipgloss.Color(Red)).Background(lipgloss.Color(Mantle))
	HintSep      = lipgloss.NewStyle().Foreground(lipgloss.Color(Overlay0)).Background(lipgloss.Color(Mantle))
)
