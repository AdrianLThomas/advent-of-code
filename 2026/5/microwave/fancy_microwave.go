package microwave

type Microwave struct {
	Display string
	Buttons []Button
}

func NewMicrowave(rawButtons []string) *Microwave {
	buttons := make([]Button, 0, len(rawButtons))

	for _, b := range rawButtons {
		buttons = append(buttons, NewButton(b))
	}

	return &Microwave{
		Display: "0",
		Buttons: buttons,
	}
}
