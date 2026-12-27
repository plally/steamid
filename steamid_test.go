package steamid

import (
	"errors"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

// Spec values, written as literals so the tests do not depend on the
// package's own constants.
const (
	specBase        SteamID = 76561197960265728 // account id 0
	specMinSteamID  SteamID = 76561197960265729 // account id 1
	specMaxSteamID  SteamID = 76561202255233023 // account id 2^32-1
	specMaxZ                = 2147483647        // largest Z in STEAM_X:Y:Z
	specMaxAccount          = 4294967295        // largest N in [U:1:N]
	specGroupSteam  SteamID = 103582791429521408
	specMaxUint64ID SteamID = math.MaxUint64
)

type parseFunc func(string) (SteamID, error)

// assertInvalid checks the full error contract for a rejected input: the
// error wraps ErrInvalid, the returned id is 0, and the message names the
// parser and contains the quoted input.
func assertInvalid(t *testing.T, kind string, parse parseFunc, in string) {
	t.Helper()
	out, err := parse(in)
	if err == nil {
		t.Fatalf("%s(%q) = %d, want error", kind, in, out)
	}
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("%s(%q) error %v does not wrap ErrInvalid", kind, in, err)
	}
	if out != 0 {
		t.Errorf("%s(%q) returned %d alongside an error, want 0", kind, in, out)
	}
	msg := err.Error()
	if !strings.Contains(msg, quoteInput(in)) {
		t.Errorf("%s(%q) error %q does not contain the quoted input", kind, in, msg)
	}
	if !strings.Contains(msg, kind) {
		t.Errorf("%s(%q) error %q does not name the parser", kind, in, msg)
	}
}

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
				assertInvalid(t, name, c.f, in)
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
		// Invalid ids still format their low 32 bits; nothing goes negative.
		{1, false, "STEAM_0:1:0", "[U:1:1]", "1"},
		{specBase - 1, false, "STEAM_0:1:2147483647", "[U:1:4294967295]", "76561197960265727"},
		{specBase, false, "STEAM_0:0:0", "[U:1:0]", "76561197960265728"},
		{specMaxSteamID + 1, false, "STEAM_0:0:0", "[U:1:0]", "76561202255233024"},
		{math.MaxInt64, false, "STEAM_0:1:2147483647", "[U:1:4294967295]", "9223372036854775807"},
		{specMaxUint64ID, false, "STEAM_0:1:2147483647", "[U:1:4294967295]", "18446744073709551615"},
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
	for _, s := range []string{
		"", "]", "STEAM_0",
		"STEAM_1:0:2147483648", "[U:1:4294967296]", "76561202255233024",
		"STEAM_0:0:011101", "[U:1:022202]", "076561197960287930",
		"[[U:1:1]]", "STEAM_0:0:1\n", "[U:1:\x001]", "STEAM_0:0:１",
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, in string) {
		for _, parse := range []func(string) (SteamID, error){SteamID32, SteamID64, SteamID3} {
			id, err := parse(in)
			if err != nil {
				if !errors.Is(err, ErrInvalid) || id != 0 {
					t.Fatalf("parse(%q) = %d, %v; errors must wrap ErrInvalid and return 0", in, id, err)
				}
				if !strings.Contains(err.Error(), quoteInput(in)) {
					t.Fatalf("parse(%q) error %q does not contain the quoted input", in, err)
				}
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

func TestParseBoundaries(t *testing.T) {
	const invalid SteamID = 0 // want an error
	cases := []struct {
		name  string
		kind  string
		parse parseFunc
		in    string
		want  SteamID
	}{
		// SteamID32 Z limits, with both Y values.
		{"Z=0,Y=0", "SteamID32", SteamID32, "STEAM_0:0:0", invalid},
		{"Z=0,Y=1", "SteamID32", SteamID32, "STEAM_0:1:0", specMinSteamID},
		{"Z=1,Y=0", "SteamID32", SteamID32, "STEAM_0:0:1", specMinSteamID + 1},
		{"Z=max,Y=0", "SteamID32", SteamID32, "STEAM_0:0:2147483647", specMaxSteamID - 1},
		{"Z=max,Y=1", "SteamID32", SteamID32, "STEAM_0:1:2147483647", specMaxSteamID},
		{"Z=max+1,Y=0", "SteamID32", SteamID32, "STEAM_0:0:2147483648", invalid},
		{"Z=max+1,Y=1", "SteamID32", SteamID32, "STEAM_0:1:2147483648", invalid},
		{"Z=2^32-1", "SteamID32", SteamID32, "STEAM_0:1:4294967295", invalid},
		{"Z=2^32", "SteamID32", SteamID32, "STEAM_0:0:4294967296", invalid},
		{"Z=MaxUint64", "SteamID32", SteamID32, "STEAM_0:0:18446744073709551615", invalid},
		{"Z=MaxUint64+1", "SteamID32", SteamID32, "STEAM_0:0:18446744073709551616", invalid},
		// SteamID32 X (universe) limits; X=1 is the same account as X=0.
		{"X=1,Z=0,Y=0", "SteamID32", SteamID32, "STEAM_1:0:0", invalid},
		{"X=1,Z=0,Y=1", "SteamID32", SteamID32, "STEAM_1:1:0", specMinSteamID},
		{"X=1,Z=max,Y=1", "SteamID32", SteamID32, "STEAM_1:1:2147483647", specMaxSteamID},
		{"X=1,Z=max+1,Y=0", "SteamID32", SteamID32, "STEAM_1:0:2147483648", invalid},
		{"X=2", "SteamID32", SteamID32, "STEAM_2:1:0", invalid},
		{"X=9", "SteamID32", SteamID32, "STEAM_9:1:0", invalid},
		{"X=-0", "SteamID32", SteamID32, "STEAM_-0:1:0", invalid},
		{"X=+1", "SteamID32", SteamID32, "STEAM_+1:1:0", invalid},
		{"X empty", "SteamID32", SteamID32, "STEAM_:1:0", invalid},
		{"X=00", "SteamID32", SteamID32, "STEAM_00:1:0", invalid},
		{"X=01", "SteamID32", SteamID32, "STEAM_01:1:0", invalid},
		// SteamID32 Y limits.
		{"Y=2", "SteamID32", SteamID32, "STEAM_0:2:0", invalid},
		{"Y=+1", "SteamID32", SteamID32, "STEAM_0:+1:0", invalid},
		{"Y empty", "SteamID32", SteamID32, "STEAM_0::1", invalid},
		{"Y=00", "SteamID32", SteamID32, "STEAM_0:00:1", invalid},
		{"Y=01", "SteamID32", SteamID32, "STEAM_0:01:1", invalid},
		{"Z empty", "SteamID32", SteamID32, "STEAM_0:1:", invalid},
		// SteamID3 N limits.
		{"N=0", "SteamID3", SteamID3, "[U:1:0]", invalid},
		{"N=1", "SteamID3", SteamID3, "[U:1:1]", specMinSteamID},
		{"N=2", "SteamID3", SteamID3, "[U:1:2]", specMinSteamID + 1},
		{"N=max-1", "SteamID3", SteamID3, "[U:1:4294967294]", specMaxSteamID - 1},
		{"N=max", "SteamID3", SteamID3, "[U:1:4294967295]", specMaxSteamID},
		{"N=max+1", "SteamID3", SteamID3, "[U:1:4294967296]", invalid},
		{"N=MaxUint64", "SteamID3", SteamID3, "[U:1:18446744073709551615]", invalid},
		{"N=MaxUint64+1", "SteamID3", SteamID3, "[U:1:18446744073709551616]", invalid},
		{"universe 2", "SteamID3", SteamID3, "[U:2:1]", invalid},
		// SteamID64 range limits.
		{"64=0", "SteamID64", SteamID64, "0", invalid},
		{"64=1", "SteamID64", SteamID64, "1", invalid},
		{"64=min-2", "SteamID64", SteamID64, "76561197960265727", invalid},
		{"64=min-1", "SteamID64", SteamID64, "76561197960265728", invalid},
		{"64=min", "SteamID64", SteamID64, "76561197960265729", specMinSteamID},
		{"64=min+1", "SteamID64", SteamID64, "76561197960265730", specMinSteamID + 1},
		{"64=max-1", "SteamID64", SteamID64, "76561202255233022", specMaxSteamID - 1},
		{"64=max", "SteamID64", SteamID64, "76561202255233023", specMaxSteamID},
		{"64=max+1", "SteamID64", SteamID64, "76561202255233024", invalid},
		{"64=MaxInt64+1", "SteamID64", SteamID64, "9223372036854775808", invalid},
		{"64=MaxUint64", "SteamID64", SteamID64, "18446744073709551615", invalid},
	}
	for _, c := range cases {
		t.Run(c.kind+"/"+c.name, func(t *testing.T) {
			if c.want == invalid {
				assertInvalid(t, c.kind, c.parse, c.in)
				return
			}
			got, err := c.parse(c.in)
			if err != nil {
				t.Fatalf("%s(%q): unexpected error: %v", c.kind, c.in, err)
			}
			if got != c.want {
				t.Fatalf("%s(%q) = %d, want %d", c.kind, c.in, got, c.want)
			}
		})
	}
}

func TestAccountIDZeroRejectedInEveryFormat(t *testing.T) {
	cases := []struct {
		kind  string
		parse parseFunc
		in    string
	}{
		{"SteamID32", SteamID32, "STEAM_0:0:0"},
		{"SteamID32", SteamID32, "STEAM_1:0:0"},
		{"SteamID32", SteamID32, "STEAM_0:0:00"},
		{"SteamID3", SteamID3, "[U:1:0]"},
		{"SteamID3", SteamID3, "[U:1:000]"},
		{"SteamID64", SteamID64, "76561197960265728"},
		{"SteamID64", SteamID64, "076561197960265728"},
	}
	for _, c := range cases {
		t.Run(c.kind+"/"+c.in, func(t *testing.T) {
			assertInvalid(t, c.kind, c.parse, c.in)
		})
	}
}

// TestParseErrorReasons hits every error path in the parsers and pins the
// reason each one reports, so a message always says what was wrong.
func TestParseErrorReasons(t *testing.T) {
	cases := []struct {
		kind   string
		parse  parseFunc
		in     string
		reason string
	}{
		{"SteamID32", SteamID32, "STEAM0:0:1", `must start with "STEAM_"`},
		{"SteamID32", SteamID32, "STEAM_0:0", "must have the form STEAM_X:Y:Z"},
		{"SteamID32", SteamID32, "STEAM_0:0:1:1", "must have the form STEAM_X:Y:Z"},
		{"SteamID32", SteamID32, "STEAM_2:0:1", "universe must be 0 or 1"},
		{"SteamID32", SteamID32, "STEAM_0:2:1", "Y must be 0 or 1"},
		{"SteamID32", SteamID32, "STEAM_0:0:x", "Z must be a number from 0 to 2147483647"},
		{"SteamID32", SteamID32, "STEAM_0:0:2147483648", "Z must be a number from 0 to 2147483647"},
		{"SteamID32", SteamID32, "STEAM_0:0:0", "account id 0 is not a valid account"},
		{"SteamID3", SteamID3, "U:1:1]", `must start with "[U:1:"`},
		{"SteamID3", SteamID3, "[U:1:1", `must end with "]"`},
		{"SteamID3", SteamID3, "[U:1:x]", "account id must be a number from 1 to 4294967295"},
		{"SteamID3", SteamID3, "[U:1:0]", "account id must be a number from 1 to 4294967295"},
		{"SteamID3", SteamID3, "[U:1:4294967296]", "account id must be a number from 1 to 4294967295"},
		{"SteamID64", SteamID64, "x", "must be a decimal number"},
		{"SteamID64", SteamID64, "18446744073709551616", "not an individual account in the public universe"},
		{"SteamID64", SteamID64, "76561197960265728", "not an individual account in the public universe"},
		{"SteamID64", SteamID64, "76561202255233024", "not an individual account in the public universe"},
	}
	for _, c := range cases {
		t.Run(c.kind+"/"+c.in, func(t *testing.T) {
			assertInvalid(t, c.kind, c.parse, c.in)
			_, err := c.parse(c.in)
			if err != nil && !strings.Contains(err.Error(), c.reason) {
				t.Errorf("%s(%q) error %q, want reason %q", c.kind, c.in, err, c.reason)
			}
		})
	}
}

func TestParseErrorTruncatesLongInput(t *testing.T) {
	exact := strings.Repeat("9", maxQuotedInput)
	if got := quoteInput(exact); got != strconv.Quote(exact) {
		t.Errorf("input of exactly %d bytes should not be truncated, got %s", maxQuotedInput, got)
	}

	long := "STEAM_0:0:" + strings.Repeat("1", 1<<20) // 1 MiB
	_, err := SteamID32(long)
	if err == nil {
		t.Fatal("want error")
	}
	msg := err.Error()
	if len(msg) > 256 {
		t.Fatalf("error for a 1 MiB input is %d bytes, want it truncated", len(msg))
	}
	want := strconv.Quote(long[:maxQuotedInput]) + "... (1048586 bytes)"
	if !strings.Contains(msg, want) {
		t.Fatalf("error %q does not contain truncated input %q", msg, want)
	}
}

func TestParseErrorMessageFormat(t *testing.T) {
	_, err := SteamID3("[U:1:0]")
	want := `invalid steam id: SteamID3 "[U:1:0]": account id must be a number from 1 to 4294967295`
	if err == nil || err.Error() != want {
		t.Fatalf("SteamID3(%q) error = %v, want %q", "[U:1:0]", err, want)
	}
	// Control characters are escaped, so the message stays on one line.
	_, err = SteamID32("STEAM_0:0:1\n\x00")
	if err == nil || strings.ContainsAny(err.Error(), "\n\x00") {
		t.Fatalf("SteamID32 error %q contains raw control characters", err)
	}
}

func TestParseRejectsOddInput(t *testing.T) {
	long := strings.Repeat("1", 10000)
	cases := []struct {
		name  string
		kind  string
		parse parseFunc
		in    string
	}{
		// Full-width and other non-ASCII digits.
		{"full-width Z", "SteamID32", SteamID32, "STEAM_0:0:１１１０１"},
		{"full-width X", "SteamID32", SteamID32, "STEAM_０:0:11101"},
		{"full-width Y", "SteamID32", SteamID32, "STEAM_0:０:11101"},
		{"full-width N", "SteamID3", SteamID3, "[U:1:２２２０２]"},
		{"full-width universe", "SteamID3", SteamID3, "[U:１:22202]"},
		{"full-width 64", "SteamID64", SteamID64, "７６５６１１９７９６０２８７９３０"},
		{"arabic-indic N", "SteamID3", SteamID3, "[U:1:٢٢٢٠٢]"},
		{"devanagari Z", "SteamID32", SteamID32, "STEAM_0:0:१"},
		// Non-ASCII look-alikes in the fixed parts.
		{"full-width prefix", "SteamID32", SteamID32, "ＳＴＥＡＭ_0:0:1"},
		{"full-width colon", "SteamID32", SteamID32, "STEAM_0：0:1"},
		{"full-width U", "SteamID3", SteamID3, "[Ｕ:1:1]"},
		{"full-width brackets", "SteamID3", SteamID3, "［U:1:1］"},
		{"zero-width space suffix", "SteamID32", SteamID32, "STEAM_0:0:1\u200b"},
		{"BOM prefix", "SteamID64", SteamID64, "\ufeff76561197960265729"},
		{"invalid UTF-8 in Z", "SteamID32", SteamID32, "STEAM_0:0:1\xff"},
		{"invalid UTF-8 in N", "SteamID3", SteamID3, "[U:1:\xff]"},
		{"invalid UTF-8 64", "SteamID64", SteamID64, "\xff76561197960265729"},
		// NUL bytes.
		{"NUL suffix", "SteamID32", SteamID32, "STEAM_0:0:1\x00"},
		{"NUL prefix", "SteamID32", SteamID32, "\x00STEAM_0:0:1"},
		{"NUL in Z", "SteamID32", SteamID32, "STEAM_0:0:\x001"},
		{"NUL in N", "SteamID3", SteamID3, "[U:1:1\x00]"},
		{"NUL after bracket", "SteamID3", SteamID3, "[U:1:1]\x00"},
		{"NUL suffix 64", "SteamID64", SteamID64, "76561197960265729\x00"},
		{"only NUL", "SteamID64", SteamID64, "\x00"},
		// Whitespace.
		{"newline suffix", "SteamID32", SteamID32, "STEAM_0:0:1\n"},
		{"CRLF suffix", "SteamID32", SteamID32, "STEAM_0:0:1\r\n"},
		{"tab suffix", "SteamID32", SteamID32, "STEAM_0:0:1\t"},
		{"tab prefix", "SteamID32", SteamID32, "\tSTEAM_0:0:1"},
		{"space after colon", "SteamID32", SteamID32, "STEAM_0: 0:1"},
		{"newline after bracket", "SteamID3", SteamID3, "[U:1:1]\n"},
		{"newline in N", "SteamID3", SteamID3, "[U:1:1\n]"},
		{"space in N", "SteamID3", SteamID3, "[U:1: 1]"},
		{"newline suffix 64", "SteamID64", SteamID64, "76561197960265729\n"},
		{"tab suffix 64", "SteamID64", SteamID64, "76561197960265729\t"},
		{"space suffix 64", "SteamID64", SteamID64, "76561197960265729 "},
		{"only spaces 64", "SteamID64", SteamID64, "   "},
		// Very long input.
		{"10k digits Z", "SteamID32", SteamID32, "STEAM_0:0:" + long},
		{"10k colons", "SteamID32", SteamID32, "STEAM_" + strings.Repeat(":", 10000)},
		{"10k digits N", "SteamID3", SteamID3, "[U:1:" + long + "]"},
		{"10k brackets", "SteamID3", SteamID3, strings.Repeat("[", 5000) + strings.Repeat("]", 5000)},
		{"10k digits 64", "SteamID64", SteamID64, long},
		// Brackets.
		{"double brackets", "SteamID3", SteamID3, "[[U:1:1]]"},
		{"extra closing bracket", "SteamID3", SteamID3, "[U:1:1]]"},
		{"extra opening bracket", "SteamID3", SteamID3, "[[U:1:1]"},
		{"nested brackets in N", "SteamID3", SteamID3, "[U:1:[1]]"},
		{"two ids", "SteamID3", SteamID3, "[U:1:1][U:1:1]"},
		{"empty brackets", "SteamID3", SteamID3, "[]"},
		{"prefix only", "SteamID3", SteamID3, "[U:1:"},
		{"lowercase u", "SteamID3", SteamID3, "[u:1:1]"},
		{"extra segment", "SteamID3", SteamID3, "[U:1:1:1]"},
		{"instance suffix", "SteamID3", SteamID3, "[U:1:22202:0]"},
		{"brackets around 32", "SteamID32", SteamID32, "[STEAM_0:0:1]"},
		// Other number syntaxes.
		{"hex Z", "SteamID32", SteamID32, "STEAM_0:0:0x1"},
		{"exponent Z", "SteamID32", SteamID32, "STEAM_0:0:1e3"},
		{"decimal point Z", "SteamID32", SteamID32, "STEAM_0:0:1.0"},
		{"hex N", "SteamID3", SteamID3, "[U:1:0x1]"},
		{"underscore N", "SteamID3", SteamID3, "[U:1:1_000]"},
		{"hex 64", "SteamID64", SteamID64, "0x110000100000001"},
		{"exponent 64", "SteamID64", SteamID64, "7.6561197960265729e16"},
		{"underscore 64", "SteamID64", SteamID64, "76_561_197_960_265_729"},
		// Mixed case prefix.
		{"title case prefix", "SteamID32", SteamID32, "Steam_0:0:1"},
		{"missing underscore prefix", "SteamID32", SteamID32, "STEAMx0:0:1"},
		// Wrong parser for the format.
		{"SteamID3 given to SteamID32", "SteamID32", SteamID32, "[U:1:1]"},
		{"SteamID64 given to SteamID32", "SteamID32", SteamID32, "76561197960265729"},
		{"SteamID32 given to SteamID3", "SteamID3", SteamID3, "STEAM_0:1:0"},
		{"SteamID64 given to SteamID3", "SteamID3", SteamID3, "76561197960265729"},
		{"SteamID32 given to SteamID64", "SteamID64", SteamID64, "STEAM_0:1:0"},
		{"SteamID3 given to SteamID64", "SteamID64", SteamID64, "[U:1:1]"},
	}
	seen := map[string]bool{}
	for _, c := range cases {
		name := c.kind + "/" + c.name
		if seen[name] {
			t.Fatalf("duplicate subtest name %q", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			assertInvalid(t, c.kind, c.parse, c.in)
		})
	}
}

// TestLeadingZeros documents current behaviour: numeric parts are parsed with
// strconv.ParseUint, so leading zeros in Z, N and the SteamID64 are accepted
// (but not in X or Y, which must be exactly "0" or "1"). The String methods
// always produce the canonical form without leading zeros.
func TestLeadingZeros(t *testing.T) {
	accepted := []struct {
		kind  string
		parse parseFunc
		in    string
		want  SteamID
	}{
		{"SteamID32", SteamID32, "STEAM_0:0:011101", 76561197960287930},
		{"SteamID32", SteamID32, "STEAM_1:0:0011101", 76561197960287930},
		{"SteamID32", SteamID32, "STEAM_0:1:00", specMinSteamID},
		{"SteamID32", SteamID32, "STEAM_0:1:02147483647", specMaxSteamID},
		{"SteamID32", SteamID32, "STEAM_0:0:" + strings.Repeat("0", 10000) + "11101", 76561197960287930},
		{"SteamID3", SteamID3, "[U:1:022202]", 76561197960287930},
		{"SteamID3", SteamID3, "[U:1:00000000001]", specMinSteamID},
		{"SteamID3", SteamID3, "[U:1:04294967295]", specMaxSteamID},
		{"SteamID3", SteamID3, "[U:1:" + strings.Repeat("0", 10000) + "22202]", 76561197960287930},
		{"SteamID64", SteamID64, "076561197960287930", 76561197960287930},
		{"SteamID64", SteamID64, "0076561202255233023", specMaxSteamID},
	}
	for _, c := range accepted {
		name := c.in
		if len(name) > 40 {
			name = name[:20] + "...(" + strconv.Itoa(len(c.in)) + " bytes)"
		}
		t.Run("accepted/"+c.kind+"/"+name, func(t *testing.T) {
			got, err := c.parse(c.in)
			if err != nil {
				t.Fatalf("%s(%q): unexpected error: %v", c.kind, c.in, err)
			}
			if got != c.want {
				t.Fatalf("%s(%q) = %d, want %d", c.kind, c.in, got, c.want)
			}
			// The canonical outputs carry no leading zeros and re-parse to
			// the same id.
			for _, rt := range []struct {
				parse parseFunc
				s     string
			}{
				{SteamID32, got.SteamID32String()},
				{SteamID3, got.SteamID3String()},
				{SteamID64, got.SteamID64String()},
			} {
				if rt.s == c.in {
					t.Errorf("canonical form %q equals non-canonical input", rt.s)
				}
				back, err := rt.parse(rt.s)
				if err != nil || back != got {
					t.Errorf("re-parsing canonical %q gave %d, %v; want %d", rt.s, back, err, got)
				}
			}
		})
	}

	// Leading zeros never bypass the range checks.
	rejected := []struct {
		kind  string
		parse parseFunc
		in    string
	}{
		{"SteamID32", SteamID32, "STEAM_0:0:02147483648"},
		{"SteamID32", SteamID32, "STEAM_0:0:000"},
		{"SteamID32", SteamID32, "STEAM_00:0:1"},
		{"SteamID32", SteamID32, "STEAM_0:00:1"},
		{"SteamID32", SteamID32, "STEAM_0:01:1"},
		{"SteamID3", SteamID3, "[U:1:04294967296]"},
		{"SteamID3", SteamID3, "[U:1:00]"},
		{"SteamID3", SteamID3, "[U:01:1]"},
		{"SteamID64", SteamID64, "076561197960265728"},
		{"SteamID64", SteamID64, "076561202255233024"},
		{"SteamID64", SteamID64, "00"},
	}
	for _, c := range rejected {
		t.Run("rejected/"+c.kind+"/"+c.in, func(t *testing.T) {
			assertInvalid(t, c.kind, c.parse, c.in)
		})
	}
}

func TestAccountIDAndIsValid(t *testing.T) {
	cases := []struct {
		name    string
		id      SteamID
		account uint32
		valid   bool
	}{
		{"zero value", 0, 0, false},
		{"one", 1, 1, false},
		{"base-1", specBase - 1, specMaxAccount, false},
		{"base (account 0)", specBase, 0, false},
		{"min", specMinSteamID, 1, true},
		{"min+1", specMinSteamID + 1, 2, true},
		{"example", 76561197960287930, 22202, true},
		{"account 2^31-1", specBase + specMaxZ, specMaxZ, true},
		{"account 2^31", specBase + 1<<31, 1 << 31, true},
		{"max-1", specMaxSteamID - 1, specMaxAccount - 1, true},
		{"max", specMaxSteamID, specMaxAccount, true},
		{"max+1", specMaxSteamID + 1, 0, false},
		{"max+2", specMaxSteamID + 2, 1, false},
		{"group", specGroupSteam, 0, false},
		{"group+1", specGroupSteam + 1, 1, false},
		{"MaxInt64", math.MaxInt64, specMaxAccount, false},
		{"MaxInt64+1", 1 << 63, 0, false},
		{"MaxUint64", specMaxUint64ID, specMaxAccount, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.id.AccountID(); got != c.account {
				t.Errorf("SteamID(%d).AccountID() = %d, want %d", uint64(c.id), got, c.account)
			}
			if got := c.id.IsValid(); got != c.valid {
				t.Errorf("SteamID(%d).IsValid() = %v, want %v", uint64(c.id), got, c.valid)
			}
		})
	}
}

// TestCrossFormatRoundTrip checks, for edge account ids and many random ones
// (fixed seed), that every String output parses back to the same SteamID and
// that the outputs have the documented shape.
func TestCrossFormatRoundTrip(t *testing.T) {
	accounts := []uint32{
		1, 2, 3, 22202, 900083090,
		1<<31 - 2, 1<<31 - 1, 1 << 31, 1<<31 + 1,
		specMaxAccount - 2, specMaxAccount - 1, specMaxAccount,
	}
	for shift := 1; shift < 32; shift++ {
		accounts = append(accounts, 1<<shift-1, 1<<shift, 1<<shift+1)
	}
	rng := rand.New(rand.NewSource(20240601))
	for i := 0; i < 20000; i++ {
		if a := rng.Uint32(); a != 0 {
			accounts = append(accounts, a)
		}
	}

	failures := 0
	for _, account := range accounts {
		if err := checkRoundTrip(account); err != "" {
			t.Errorf("account %d: %s", account, err)
			if failures++; failures > 10 {
				t.Fatal("too many failures")
			}
		}
	}
}

func checkRoundTrip(account uint32) string {
	id := specBase + SteamID(account)
	if !id.IsValid() {
		return "IsValid() = false"
	}
	if id.AccountID() != account {
		return "AccountID() = " + strconv.FormatUint(uint64(id.AccountID()), 10)
	}

	a := strconv.FormatUint(uint64(account), 10)
	want32 := "STEAM_0:" + strconv.FormatUint(uint64(account%2), 10) + ":" + strconv.FormatUint(uint64(account/2), 10)
	want3 := "[U:1:" + a + "]"
	want64 := strconv.FormatUint(uint64(specBase)+uint64(account), 10)
	if got := id.SteamID32String(); got != want32 {
		return "SteamID32String() = " + got + ", want " + want32
	}
	if got := id.SteamID3String(); got != want3 {
		return "SteamID3String() = " + got + ", want " + want3
	}
	if got := id.SteamID64String(); got != want64 {
		return "SteamID64String() = " + got + ", want " + want64
	}

	for _, rt := range []struct {
		parse parseFunc
		s     string
	}{
		{SteamID32, want32},
		{SteamID32, "STEAM_1" + strings.TrimPrefix(want32, "STEAM_0")},
		{SteamID3, want3},
		{SteamID64, want64},
	} {
		back, err := rt.parse(rt.s)
		if err != nil {
			return "parsing " + rt.s + ": " + err.Error()
		}
		if back != id {
			return "parsing " + rt.s + " gave " + back.SteamID64String()
		}
		if back.AccountID() != account {
			return "parsing " + rt.s + " changed the account id"
		}
	}
	return ""
}
