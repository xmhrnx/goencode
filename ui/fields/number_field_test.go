package fields

import "testing"

func TestNumberCommit(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{" 2.5 ", "2.5"}, {"", ""}, {"-1", "unchanged"}, {"11", "unchanged"},
		{"NaN", "unchanged"}, {"+Inf", "unchanged"}, {"bad", "unchanged"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			got := "unchanged"
			f := numberField{min: 0, max: 10, onChange: func(s string) { got = s }}
			f.commit(tt.input)
			if got != tt.want {
				t.Errorf("committed %q, want %q", got, tt.want)
			}
		})
	}
}
