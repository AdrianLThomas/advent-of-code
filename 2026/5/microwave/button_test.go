package microwave

import "testing"

func Test_NormalButton_Press_Appends(t *testing.T) {
	actual := "1"
	expected := "122"
	b := &NormalButton{Label: "2"}

	actual = b.Press(actual)
	actual = b.Press(actual)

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

func Test_MultiplyButton_Press_Multiplies(t *testing.T) {
	existingDisplay := "123"
	expected := "1353"
	b := &MultiplyButton{Label: "11"}

	actual := b.Press(existingDisplay)

	if actual != expected {
		t.Errorf("Expected: %s, Actual: %s", expected, actual)
	}
}

func Test_MultiplyButton_Press_ReturnsZeroWhenDisplayZero(t *testing.T) {
	existingDisplay := "0"
	expected := "0"
	b := &MultiplyButton{Label: "11"}

	actual := b.Press(existingDisplay)

	if actual != expected {
		t.Errorf("Expected: %s, Actual: %s", expected, actual)
	}
}
