// Open-sourced by BaoLT

package combat

import "testing"

func TestParseSkillLearnInt(t *testing.T) {
	cases := []struct {
		in   interface{}
		want int
		ok   bool
	}{
		{float64(1841), 1841, true},
		{"1841", 1841, true},
		{" 1841 ", 1841, true},
		{"1841.0", 1841, true},
		{1841, 1841, true},
		{"", 0, false},
		{"abc", 0, false},
		{nil, 0, false},
		{true, 0, false},
	}
	for _, tc := range cases {
		got, ok := parseSkillLearnInt(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("parseSkillLearnInt(%#v) = %d, %v; want %d, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseSkillLearnPosition(t *testing.T) {
	pos, provided, err := parseSkillLearnPosition([]interface{}{"1841", "3"})
	if err != nil || !provided || pos == nil || *pos != 3 {
		t.Fatalf("string position: got %v, %v, %v", pos, provided, err)
	}

	pos, provided, err = parseSkillLearnPosition([]interface{}{float64(1841), float64(5)})
	if err != nil || !provided || pos == nil || *pos != 5 {
		t.Fatalf("number position: got %v, %v, %v", pos, provided, err)
	}

	for _, clear := range []interface{}{nil, "", "0", float64(0), "-1"} {
		pos, provided, err = parseSkillLearnPosition([]interface{}{"1841", clear})
		if err != nil || !provided || pos != nil {
			t.Fatalf("clear position %#v: got %v, %v, %v", clear, pos, provided, err)
		}
	}

	pos, provided, err = parseSkillLearnPosition([]interface{}{"1841"})
	if err != nil || provided || pos != nil {
		t.Fatalf("missing position: got %v, %v, %v", pos, provided, err)
	}

	if _, _, err = parseSkillLearnPosition([]interface{}{"1841", "x"}); err == nil {
		t.Fatalf("expected error for bad position")
	}
}
