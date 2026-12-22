package game

type Color string

const (
	Red       Color = "red"
	Blue      Color = "blue"
	Green     Color = "green"
	Yellow    Color = "yellow"
	WildColor Color = "wild"
)

type CardType string

const (
	Number  CardType = "number"
	Skip    CardType = "skip"
	Reverse CardType = "reverse"
	DrawTwo CardType = "draw_two"
	Wild    CardType = "wild"
)

type Card struct {
	ID    string   `json:"id"`
	Color Color    `json:"color"`
	Type  CardType `json:"type"`
	Value int      `json:"value"`
}
