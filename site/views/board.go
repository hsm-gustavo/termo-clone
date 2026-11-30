package views

type Mark int

const (
	Empty Mark = iota
	Absent
	Present
	Exact
)

func (m Mark) Class() string {
	return [...]string{"", "absent", "present", "exact"}[m]
}

func (m Mark) Description() string {
	return [...]string{"", "fora da palavra", "em outra posição", "na posição certa"}[m]
}

type Tile struct {
	Letter string
	Mark   Mark
}

type Board struct {
	Date, Day, Message string
	Rows               [5][5]Tile
	Keys               map[rune]Mark
	Used               int
	Won, Done          bool
}
