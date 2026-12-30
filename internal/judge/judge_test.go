package judge

import "testing"

func TestAccepts(t *testing.T) {
	for _, test := range []struct {
		got, want string
		mode      Mode
		accepted  bool
	}{
		{"[0,1]", "[0,1]", Exact, true},
		{"[1,0]", "[0,1]", Exact, false},
		{"[1,0]", "[0,1]", Unordered, true},
		{"[[2,1],[3]]", "[[3],[1,2]]", Unordered, false},
		{"[[2,1],[3]]", "[[3],[1,2]]", DeepUnordered, true},
		{"0.333333", "0.33333", Exact, true},
		{"9007199254740993", "9007199254740992", Exact, false},
		{"2", "2.00000", Exact, true},
		{"null", "[]", Exact, false},
	} {
		if Accepts(test.got, []string{test.want}, test.mode) != test.accepted {
			t.Errorf("%+v", test)
		}
	}
	if !Accepts("2", []string{"1", "2"}, Exact) {
		t.Error("any listed answer should be accepted")
	}
}
