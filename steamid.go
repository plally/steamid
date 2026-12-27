// Package steamid converts individual Steam account IDs between the
// SteamID32 ('STEAM_0:0:11101'), SteamID3 ('[U:1:22202]') and SteamID64
// ('76561197960287930') formats.
package steamid

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SteamID is a SteamID64 for an individual account in the public universe.
type SteamID uint64

const (
	// steamIDBase is the SteamID64 of account ID 0 (individual account,
	// public universe, desktop instance).
	steamIDBase = 76561197960265728

	maxAccountID = 1<<32 - 1
	minSteamID64 = steamIDBase + 1
	maxSteamID64 = steamIDBase + maxAccountID
)

// ErrInvalid is returned (wrapped) by all parse functions for malformed or
// out-of-range input. Check with errors.Is.
var ErrInvalid = errors.New("invalid steam id")

// maxQuotedInput caps how much of the input is echoed into error messages,
// so huge untrusted inputs don't produce huge errors (and log lines).
const maxQuotedInput = 64

// quoteInput quotes s for an error message, truncating long inputs.
func quoteInput(s string) string {
	if len(s) <= maxQuotedInput {
		return strconv.Quote(s)
	}
	return fmt.Sprintf("%s... (%d bytes)", strconv.Quote(s[:maxQuotedInput]), len(s))
}

func invalid(kind, input, reason string) error {
	return fmt.Errorf("%w: %s %s: %s", ErrInvalid, kind, quoteInput(input), reason)
}

// parseAccountID parses a non-zero 32-bit account ID made of ASCII digits
// only (no sign, spaces or underscores).
func parseAccountID(s string) (uint32, bool) {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil || n == 0 {
		return 0, false
	}
	return uint32(n), true
}

func fromAccountID(accountID uint32) SteamID {
	return SteamID(steamIDBase + uint64(accountID))
}

// SteamID3 parses steam ids in the form '[U:1:22202]'.
func SteamID3(steamString string) (SteamID, error) {
	const kind = "SteamID3"

	rest, ok := strings.CutPrefix(steamString, "[U:1:")
	if !ok {
		return 0, invalid(kind, steamString, `must start with "[U:1:"`)
	}
	rest, ok = strings.CutSuffix(rest, "]")
	if !ok {
		return 0, invalid(kind, steamString, `must end with "]"`)
	}

	accountID, ok := parseAccountID(rest)
	if !ok {
		return 0, invalid(kind, steamString, "account id must be a number from 1 to 4294967295")
	}

	return fromAccountID(accountID), nil
}

// SteamID32 parses steam ids in the form 'STEAM_X:Y:Z', where the universe X
// is 0 or 1 (both refer to the public universe), Y is 0 or 1, Z is at most
// 2147483647, and the account ID Z*2+Y is non-zero (STEAM_0:0:0 is rejected).
func SteamID32(steamString string) (SteamID, error) {
	const kind = "SteamID32"

	rest, ok := strings.CutPrefix(steamString, "STEAM_")
	if !ok {
		return 0, invalid(kind, steamString, `must start with "STEAM_"`)
	}

	parts := strings.Split(rest, ":")
	if len(parts) != 3 {
		return 0, invalid(kind, steamString, "must have the form STEAM_X:Y:Z")
	}

	if parts[0] != "0" && parts[0] != "1" {
		return 0, invalid(kind, steamString, "universe must be 0 or 1")
	}

	var y uint32
	switch parts[1] {
	case "0":
		y = 0
	case "1":
		y = 1
	default:
		return 0, invalid(kind, steamString, "Y must be 0 or 1")
	}

	// Z*2+Y must fit in a 32-bit account ID, so Z is at most 2^31-1.
	z, err := strconv.ParseUint(parts[2], 10, 32)
	if err != nil || z > 1<<31-1 {
		return 0, invalid(kind, steamString, "Z must be a number from 0 to 2147483647")
	}

	accountID := uint32(z)*2 + y
	if accountID == 0 {
		return 0, invalid(kind, steamString, "account id 0 is not a valid account")
	}

	return fromAccountID(accountID), nil
}

// SteamID64 parses steam ids in the form '76561197960287930'. Only
// individual accounts in the public universe are accepted
// (76561197960265729 to 76561202255233023).
func SteamID64(steamString string) (SteamID, error) {
	const kind = "SteamID64"

	const outOfRange = "not an individual account in the public universe"

	i, err := strconv.ParseUint(steamString, 10, 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, invalid(kind, steamString, outOfRange)
		}
		return 0, invalid(kind, steamString, "must be a decimal number")
	}

	if i < minSteamID64 || i > maxSteamID64 {
		return 0, invalid(kind, steamString, outOfRange)
	}

	return SteamID(i), nil
}

// AccountID returns the 32-bit account ID (the number in '[U:1:22202]'),
// which is the low 32 bits of the SteamID64. It never underflows, but for
// IDs that IsValid reports false the result is not meaningful.
func (s SteamID) AccountID() uint32 {
	return uint32(s)
}

// IsValid reports whether s is an individual account in the public
// universe, i.e. something the parse functions in this package can return.
// The zero value is not valid. Other real Steam IDs, such as groups, game
// servers or other universes, also report false.
func (s SteamID) IsValid() bool {
	return s >= minSteamID64 && s <= maxSteamID64
}

// SteamID32String returns the steam id in the form 'STEAM_0:0:11101'.
// The universe is always written as 0, the Garry's Mod/Source convention.
// Only meaningful when s.IsValid(); otherwise it uses the low 32 bits of s,
// which may name an unrelated account.
func (s SteamID) SteamID32String() string {
	accountID := s.AccountID()
	return fmt.Sprintf("STEAM_0:%d:%d", accountID%2, accountID/2)
}

// SteamID64String returns the steam id in the form '76561197960287930'.
func (s SteamID) SteamID64String() string {
	return strconv.FormatUint(uint64(s), 10)
}

// SteamID3String returns the steam id in the form '[U:1:22202]'.
// Only meaningful when s.IsValid(); otherwise it uses the low 32 bits of s,
// which may name an unrelated account.
func (s SteamID) SteamID3String() string {
	return fmt.Sprintf("[U:1:%d]", s.AccountID())
}
