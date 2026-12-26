package microwave

import (
	"strconv"
	"strings"
)

type Button interface {
	Press(currentDisplay string) string
}

type NormalButton struct {
	Label string
}

func (b *NormalButton) Press(currentDisplay string) string {
	if currentDisplay == "0" {
		return b.Label
	}

	return currentDisplay + b.Label
}

type MultiplyButton struct {
	NormalButton
}

type DivideButton struct {
	NormalButton
}

func (b *MultiplyButton) Press(currentDisplay string) string {
	current, _ := strconv.Atoi(currentDisplay)
	label, _ := strconv.Atoi(b.Label)

	return strconv.Itoa(current * label)
}

func (b *DivideButton) Press(currentDisplay string) string {
	if currentDisplay == "0" {
		return currentDisplay
	}

	current, _ := strconv.Atoi(currentDisplay)
	label, _ := strconv.Atoi(b.Label)

	return strconv.Itoa(current / label)
}

func NewButton(command string) Button {
	if strings.Contains(command, "*") {
		return &MultiplyButton{
			Label: command,
		}
	}

	return &NormalButton{
		Label: command,
	}
}
