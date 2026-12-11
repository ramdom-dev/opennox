package opennox

import (
	"fmt"
	"strconv"
	"strings"
)

// spawnArgs is the parsed form of the arguments after "cheat spawn".
type spawnArgs struct {
	Type  string
	Count int
	// Mods holds modifier names by slot:
	// 0 = material, 1 = quality/effectiveness, 2 = enchant1, 3 = enchant2.
	Mods [4]string
}

// parseSpawnArgs parses the arguments that follow the "spawn" console command.
// It accepts the legacy "spawn <type> [count]" form and the extended
// "spawn <type> [count] [key=value...]" form.
func parseSpawnArgs(tokens []string) (spawnArgs, error) {
	var args spawnArgs
	args.Count = 1

	if len(tokens) == 0 {
		return args, fmt.Errorf("expected an object name")
	}
	args.Type = tokens[0]

	countSet := false
	slotSet := [4]bool{}

	for _, tok := range tokens[1:] {
		if key, val, ok := strings.Cut(tok, "="); ok {
			key = strings.ToLower(key)
			if val == "" {
				return args, fmt.Errorf("empty value for %q", key)
			}

			switch key {
			case "count":
				if countSet {
					return args, fmt.Errorf("count specified more than once")
				}
				n, err := strconv.Atoi(val)
				if err != nil {
					return args, fmt.Errorf("count must be an integer: %q", val)
				}
				if n < 0 {
					return args, fmt.Errorf("count must not be negative")
				}
				args.Count = n
				countSet = true

			case "material":
				if slotSet[0] {
					return args, fmt.Errorf("material specified more than once")
				}
				args.Mods[0] = val
				slotSet[0] = true

			case "quality", "effectiveness":
				if slotSet[1] {
					return args, fmt.Errorf("quality specified more than once")
				}
				args.Mods[1] = val
				slotSet[1] = true

			case "enchant1":
				if slotSet[2] {
					return args, fmt.Errorf("enchant1 specified more than once")
				}
				args.Mods[2] = val
				slotSet[2] = true

			case "enchant2":
				if slotSet[3] {
					return args, fmt.Errorf("enchant2 specified more than once")
				}
				args.Mods[3] = val
				slotSet[3] = true

			default:
				return args, fmt.Errorf("unknown option %q", key)
			}
			continue
		}

		if countSet {
			return args, fmt.Errorf("unexpected argument %q", tok)
		}
		n, err := strconv.Atoi(tok)
		if err != nil {
			return args, fmt.Errorf("expected a count or key=value, got %q", tok)
		}
		if n < 0 {
			return args, fmt.Errorf("count must not be negative")
		}
		args.Count = n
		countSet = true
	}

	return args, nil
}
