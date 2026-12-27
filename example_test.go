package steamid_test

import (
	"errors"
	"fmt"

	"github.com/plally/steamid"
)

func ExampleSteamID32() {
	id, err := steamid.SteamID32("STEAM_0:0:11101")
	if err != nil {
		panic(err)
	}
	fmt.Println(id.SteamID64String())
	fmt.Println(id.SteamID3String())

	// STEAM_1 (used by CS:GO and others) is the same account.
	same, _ := steamid.SteamID32("STEAM_1:0:11101")
	fmt.Println(same == id, same.SteamID32String())
	// Output:
	// 76561197960287930
	// [U:1:22202]
	// true STEAM_0:0:11101
}

func ExampleSteamID3() {
	id, err := steamid.SteamID3("[U:1:22202]")
	if err != nil {
		panic(err)
	}
	fmt.Println(id.AccountID())
	fmt.Println(id.SteamID32String())
	fmt.Println(id.SteamID64String())
	// Output:
	// 22202
	// STEAM_0:0:11101
	// 76561197960287930
}

func ExampleSteamID64() {
	id, err := steamid.SteamID64("76561197960287930")
	if err != nil {
		panic(err)
	}
	fmt.Println(id.IsValid())
	fmt.Println(id.SteamID32String())
	fmt.Println(id.SteamID3String())
	// Output:
	// true
	// STEAM_0:0:11101
	// [U:1:22202]
}

func ExampleErrInvalid() {
	// A group, not an individual account.
	id, err := steamid.SteamID64("103582791429521408")
	if errors.Is(err, steamid.ErrInvalid) {
		fmt.Println(id, err)
	}

	// Surrounding whitespace is not trimmed.
	_, err = steamid.SteamID32("STEAM_0:0:11101\n")
	if errors.Is(err, steamid.ErrInvalid) {
		fmt.Println(err)
	}
	// Output:
	// 0 invalid steam id: SteamID64 "103582791429521408": not an individual account in the public universe
	// invalid steam id: SteamID32 "STEAM_0:0:11101\n": Z must be a number from 0 to 2147483647
}
