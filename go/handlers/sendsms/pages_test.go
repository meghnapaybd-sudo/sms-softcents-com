package sendsms

import (
	"reflect"
	"testing"
)

func TestExtractNumbersFromCsvAndTxt(t *testing.T) {
	content := "Number,Name\n01712345678,Rahim\n8801912345678,Karim\n01712345678,Duplicate\nnot-a-number,X\n01812345678\n"
	got := ExtractNumbers(content)
	want := []string{"8801712345678", "8801912345678", "8801812345678"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ExtractNumbers = %v, want %v", got, want)
	}
}

func TestApplyRange(t *testing.T) {
	numbers := []string{"a", "b", "c", "d", "e"}
	cases := []struct {
		start, end int64
		want       []string
	}{
		{0, 0, numbers},
		{1, 0, numbers},
		{2, 4, []string{"b", "c", "d"}},
		{3, 99, []string{"c", "d", "e"}},
		{9, 0, nil},
		{4, 2, nil},
	}
	for _, tc := range cases {
		if got := ApplyRange(numbers, tc.start, tc.end); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ApplyRange(%d,%d) = %v, want %v", tc.start, tc.end, got, tc.want)
		}
	}
}

func TestParseSchedule(t *testing.T) {
	if at, err := ParseSchedule("now", ""); at != nil || err != nil {
		t.Fatalf("now = %v, %v", at, err)
	}
	if _, err := ParseSchedule("schedule", ""); err == nil {
		t.Fatal("schedule without datetime must error")
	}
	at, err := ParseSchedule("schedule", "2030-01-02T03:04")
	if err != nil || at == nil || at.Year() != 2030 {
		t.Fatalf("schedule = %v, %v", at, err)
	}
	if _, err := ParseSchedule("schedule", "garbage"); err == nil {
		t.Fatal("garbage schedule must error")
	}
}
