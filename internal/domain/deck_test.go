package domain

import "testing"

func TestValidateVoteNumericStrict(t *testing.T) {
	valid := []string{"0", "5", "12.5", ".5", "1000000", "12.345678"}
	for _, v := range valid {
		if err := ValidateVote("hours", v); err != nil {
			t.Errorf("ValidateVote(hours, %q) = %v, want nil", v, err)
		}
	}
	invalid := []string{"", "1e3", "0x10", "+5", "-1", "5.", "5..5", "1,5", "12.3456789", "1000001", "abc"}
	for _, v := range invalid {
		if err := ValidateVote("hours", v); err == nil {
			t.Errorf("ValidateVote(hours, %q) = nil, want error", v)
		}
	}
}

func FuzzValidateVote(f *testing.F) {
	f.Add("fibonacci", "5")
	f.Add("hours", "12.5")
	f.Add("hours", "1e3")
	f.Add("tshirt", "XL")
	f.Fuzz(func(t *testing.T, deck, val string) {
		_ = ValidateVote(deck, val)
	})
}
