package steamid

import (
	"errors"
	"testing"
)

var validIDs = []struct {
	steamid32 string
	steamid64 string
	steamid3  string
	expected  SteamID
}{
	{"STEAM_0:0:450041545", "76561198860348818", "[U:1:900083090]", 76561198860348818},
	{"STEAM_0:0:11101", "76561197960287930", "[U:1:22202]", 76561197960287930},
	{"STEAM_0:1:0", "76561197960265729", "[U:1:1]", 76561197960265729},                   // smallest account
	{"STEAM_0:1:2147483647", "76561202255233023", "[U:1:4294967295]", 76561202255233023}, // largest account
}

func TestParseValid(t *testing.T) {
	for _, v := range validIDs {
		t.Run(v.steamid64, func(t *testing.T) {
			parsers := map[string]struct {
				f  func(string) (SteamID, error)
				in string
			}{
				"SteamID32": {SteamID32, v.steamid32},
				"SteamID64": {SteamID64, v.steamid64},
				"SteamID3":  {SteamID3, v.steamid3},
			}
			for name, p := range parsers {
				out, err := p.f(p.in)
				if err != nil {
					t.Fatalf("%s(%q): unexpected error: %v", name, p.in, err)
				}
				if out != v.expected {
					t.Fatalf("%s(%q) = %d, want %d", name, p.in, out, v.expected)
				}
			}
		})
	}
}

func TestStringMethods(t *testing.T) {
	for _, v := range validIDs {
		t.Run(v.steamid64, func(t *testing.T) {
			if got := v.expected.SteamID32String(); got != v.steamid32 {
				t.Errorf("SteamID32String() = %q, want %q", got, v.steamid32)
			}
			if got := v.expected.SteamID64String(); got != v.steamid64 {
				t.Errorf("SteamID64String() = %q, want %q", got, v.steamid64)
			}
			if got := v.expected.SteamID3String(); got != v.steamid3 {
				t.Errorf("SteamID3String() = %q, want %q", got, v.steamid3)
			}
			if !v.expected.IsValid() {
				t.Errorf("IsValid() = false, want true")
			}
		})
	}
}

func TestSteamID32UniverseOne(t *testing.T) {
	// STEAM_1 (used by CS:GO and others) refers to the same account as STEAM_0.
	out, err := SteamID32("STEAM_1:0:11101")
	if err != nil {
		t.Fatal(err)
	}
	if out != 76561197960287930 {
		t.Fatalf("got %d", out)
	}
}

func TestParseInvalid(t *testing.T) {
	cases := map[string]struct {
		f      func(string) (SteamID, error)
		inputs []string
	}{
		"SteamID32": {SteamID32, []string{
			"",
			"STEAM_0",
			"STEAM_0:0",
			"STEAM_0:0:",
			"STEAM_0:0:11101:5",
			"xxxxxxxx0x11101", // used to parse as STEAM_0:0:11101
			"steam_0:0:11101",
			"STEAM_2:0:11101", // universe out of range
			"STEAM_10:0:11101",
			"STEAM_0:5:11101", // used to silently produce another account
			"STEAM_0:-1:11101",
			"STEAM_0:0:-5", // used to produce an ID below the base
			"STEAM_0:0:+5",
			"STEAM_0:0:1_000",
			"STEAM_0:0: 11101",
			"STEAM_0:0:11101 ",
			"STEAM_0:0:2147483648",          // Z too large for a 32-bit account id
			"STEAM_0:0:4611686018427387904", // used to overflow to a negative SteamID64
			"STEAM_0:0:0",                   // account id 0
		}},
		"SteamID3": {SteamID3, []string{
			"", // used to panic
			"]",
			"[U:1:]",
			"[U:1:22202",
			"U:1:22202]",
			"[G:1:22202]", // group, used to parse as an individual
			"[U:0:22202]",
			"a:b:22202x", // used to parse as [U:1:22202]
			"[U:1:-22202]",
			"[U:1:+22202]",
			"[U:1:0]",
			"[U:1:4294967296]",          // too large for 32 bits
			"[U:1:9223372036854775000]", // used to overflow to a negative SteamID64
			"[U:1:22202]x",
		}},
		"SteamID64": {SteamID64, []string{
			"",
			"abc",
			"+76561197960287930",
			"-76561197960287930",
			" 76561197960287930",
			"76561197960265728",  // account id 0
			"76561197960265727",  // below base
			"76561202255233024",  // above the largest individual account
			"103582791429521408", // a group
			"9223372036854775807",
			"18446744073709551615",
			"18446744073709551616",
		}},
	}
	for name, c := range cases {
		for _, in := range c.inputs {
			t.Run(name+"/"+in, func(t *testing.T) {
				out, err := c.f(in)
				if err == nil {
					t.Fatalf("%s(%q) = %d, want error", name, in, out)
				}
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("%s(%q) error %v does not wrap ErrInvalid", name, in, err)
				}
				if out != 0 {
					t.Fatalf("%s(%q) returned %d alongside an error, want 0", name, in, out)
				}
			})
		}
	}
}

func TestOutOfRangeValuesDoNotWrap(t *testing.T) {
	cases := []struct {
		id      SteamID
		valid   bool
		s32, s3 string
		s64     string
	}{
		{0, false, "STEAM_0:0:0", "[U:1:0]", "0"},
		{1 << 63, false, "STEAM_0:0:0", "[U:1:0]", "9223372036854775808"},
		{103582791429521408, false, "STEAM_0:0:0", "[U:1:0]", "103582791429521408"}, // group
	}
	for _, c := range cases {
		t.Run(c.s64, func(t *testing.T) {
			if c.id.IsValid() != c.valid {
				t.Errorf("IsValid() = %v, want %v", c.id.IsValid(), c.valid)
			}
			if got := c.id.SteamID32String(); got != c.s32 {
				t.Errorf("SteamID32String() = %q, want %q", got, c.s32)
			}
			if got := c.id.SteamID3String(); got != c.s3 {
				t.Errorf("SteamID3String() = %q, want %q", got, c.s3)
			}
			if got := c.id.SteamID64String(); got != c.s64 {
				t.Errorf("SteamID64String() = %q, want %q", got, c.s64)
			}
		})
	}
}

// FuzzParse checks that no input panics, and that anything accepted is a
// valid ID which round-trips through every format.
func FuzzParse(f *testing.F) {
	for _, v := range validIDs {
		f.Add(v.steamid32)
		f.Add(v.steamid64)
		f.Add(v.steamid3)
	}
	f.Add("")
	f.Add("]")
	f.Add("STEAM_0")

	f.Fuzz(func(t *testing.T, in string) {
		for _, parse := range []func(string) (SteamID, error){SteamID32, SteamID64, SteamID3} {
			id, err := parse(in)
			if err != nil {
				continue
			}
			if !id.IsValid() {
				t.Fatalf("parsed %q to invalid id %d", in, id)
			}
			for _, rt := range []struct {
				parse func(string) (SteamID, error)
				s     string
			}{
				{SteamID32, id.SteamID32String()},
				{SteamID64, id.SteamID64String()},
				{SteamID3, id.SteamID3String()},
			} {
				back, err := rt.parse(rt.s)
				if err != nil || back != id {
					t.Fatalf("round trip of %q via %q gave %d, %v; want %d", in, rt.s, back, err, id)
				}
			}
		}
	})
}
