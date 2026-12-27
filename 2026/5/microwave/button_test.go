package microwave

import "testing"

func Test_NormalButton_Press(t *testing.T) {
	tests := []struct {
		name            string
		label           string
		initialDisplay  string
		presses         int
		expectedDisplay string
	}{
		{
			name:            "appends label",
			label:           "2",
			initialDisplay:  "1",
			presses:         2,
			expectedDisplay: "122",
		},
		{
			name:            "replaces when zero",
			label:           "9",
			initialDisplay:  "0",
			presses:         1,
			expectedDisplay: "9",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &NormalButton{Label: tt.label}
			actual := tt.initialDisplay
			for range tt.presses {
				actual = b.Press(actual)
			}

			if actual != tt.expectedDisplay {
				t.Errorf("Expected: %s, Actual: %s", tt.expectedDisplay, actual)
			}
		})
	}
}

func Test_MultiplyButton_Press(t *testing.T) {
	tests := []struct {
		name            string
		label           string
		initialDisplay  string
		expectedDisplay string
	}{
		{
			name:            "multiplies",
			label:           "11",
			initialDisplay:  "123",
			expectedDisplay: "1353",
		},
		{
			name:            "returns zero when display zero",
			label:           "11",
			initialDisplay:  "0",
			expectedDisplay: "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &MultiplyButton{Label: tt.label}
			actual := b.Press(tt.initialDisplay)

			if actual != tt.expectedDisplay {
				t.Errorf("Expected: %s, Actual: %s", tt.expectedDisplay, actual)
			}
		})
	}
}

func Test_DivideButton_Press(t *testing.T) {
	tests := []struct {
		name            string
		label           string
		initialDisplay  string
		presses         int
		expectedDisplay string
	}{
		{
			name:            "divides by displayed value",
			label:           "7",
			initialDisplay:  "118",
			presses:         2,
			expectedDisplay: "2",
		},
		{
			name:            "replaces when zero",
			label:           "9",
			initialDisplay:  "0",
			presses:         1,
			expectedDisplay: "0",
		},
		{
			name:            "rounds down",
			label:           "2",
			initialDisplay:  "9",
			presses:         2,
			expectedDisplay: "2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &DivideButton{Label: tt.label}
			actual := tt.initialDisplay
			for range tt.presses {
				actual = b.Press(actual)
			}

			if actual != tt.expectedDisplay {
				t.Errorf("Expected: %s, Actual: %s", tt.expectedDisplay, actual)
			}
		})
	}
}

func Test_ReplaceButton_Press(t *testing.T) {
	b := &ReplaceButton{Label: "1->8"}
	actual := b.Press("101")
	expected := "808"

	if actual != expected {
		t.Errorf("Expected: %s, Actual: %s", expected, actual)
	}
}

func Test_OctalButton_Press(t *testing.T) {
	tests := []struct {
		name            string
		label           string
		initialDisplay  string
		expectedDisplay string
		presses         int
	}{
		{
			name:            "converts to octal",
			label:           "oct",
			initialDisplay:  "123",
			expectedDisplay: "173",
			presses:         1,
		},
		{
			name:            "converts to octal twice",
			label:           "oct",
			initialDisplay:  "123",
			expectedDisplay: "255",
			presses:         2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &OctalButton{Label: tt.label}

			actual := tt.initialDisplay
			for range tt.presses {
				actual = b.Press(actual)
			}

			if actual != tt.expectedDisplay {
				t.Errorf("Expected: %s, Actual: %s", tt.expectedDisplay, actual)
			}
		})
	}
}

func Test_BackspaceButton_Press(t *testing.T) {
	tests := []struct {
		name            string
		label           string
		initialDisplay  string
		expectedDisplay string
		presses         int
	}{
		{
			name:            "removes last digit",
			label:           "bksp",
			initialDisplay:  "12345",
			expectedDisplay: "1234",
			presses:         1,
		},
		{
			name:            "removes last two digits",
			label:           "bksp",
			initialDisplay:  "12345",
			expectedDisplay: "123",
			presses:         2,
		},
		{
			name:            "reverts to zero when only 1 digit",
			label:           "bksp",
			initialDisplay:  "5",
			expectedDisplay: "0",
			presses:         1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &BackspaceButton{Label: tt.label}

			actual := tt.initialDisplay
			for range tt.presses {
				actual = b.Press(actual)
			}

			if actual != tt.expectedDisplay {
				t.Errorf("Expected: %s, Actual: %s", tt.expectedDisplay, actual)
			}
		})
	}
}
