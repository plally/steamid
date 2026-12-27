[![Go Reference](https://pkg.go.dev/badge/github.com/plally/steamid.svg)](https://pkg.go.dev/github.com/plally/steamid)
[![Go Report Card](https://goreportcard.com/badge/github.com/plally/steamid)](https://goreportcard.com/report/github.com/plally/steamid)
# steamid
Convert steamIDs between their types  
Supports
- steamID32
- SteamID3
- SteamID64

### Example
```go
id, err := steamid.SteamID32("STEAM_0:0:12345")
if err != nil {
    return err
}
steamID64 := id.SteamID64String() // "76561197960290418"
```

### Validation
Only individual accounts in the public universe are accepted (`[U:1:1]` to `[U:1:4294967295]`).
Malformed or out-of-range input returns an error wrapping `ErrInvalid`:

```go
if _, err := steamid.SteamID3(input); errors.Is(err, steamid.ErrInvalid) {
    // bad input
}
```

`STEAM_0:` and `STEAM_1:` both parse to the same account; `SteamID32String` always writes `STEAM_0:`.
