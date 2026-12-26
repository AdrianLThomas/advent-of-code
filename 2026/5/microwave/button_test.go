package microwave

import "testing"

func Test_NormalButton_Press_Appends(t *testing.T) {
	existingDisplay := "1"
	expected := "12"
	b := &NormalButton{Label: "2"}

	actual := b.Press(existingDisplay)

	if actual != expected {
		t.Errorf("Expected: %s, Actual: %s", expected, actual)
	}
}

func Test_NormalButton_Press_ReplacesWhenZero(t *testing.T) {
	existingDisplay := "0"
	expected := "9"
	b := &NormalButton{Label: "9"}

	actual := b.Press(existingDisplay)

	if actual != expected {
		t.Errorf("Expected: %s, Actual: %s", expected, actual)
	}
}
