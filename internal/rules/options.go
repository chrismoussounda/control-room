package rules

import (
	"slices"
	"strings"
)

type options struct {
	given map[string]string
	plain []string
}

// Short options can be joined, to each other and to a value: "-qd" is "-q -d", and "-Hname" is "-H name".
func readOptions(args, withValue []string) options {
	o := options{given: map[string]string{}}
	for i := 0; i < len(args); i++ {
		next := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		arg := args[i]
		switch {
		case arg == "--":
			o.plain = append(o.plain, args[i+1:]...)
			return o
		case strings.HasPrefix(arg, "--"):
			name, value, attached := strings.Cut(arg, "=")
			if !attached && slices.Contains(withValue, name) {
				value = next()
			}
			o.given[name] = value
		case len(arg) > 1 && arg[0] == '-':
			for at, letter := range arg[1:] {
				name := "-" + string(letter)
				if !slices.Contains(withValue, name) {
					o.given[name] = ""
					continue
				}
				value := strings.TrimPrefix(arg[1+at+len(string(letter)):], "=")
				if value == "" {
					value = next()
				}
				o.given[name] = value
				break
			}
		default:
			o.plain = append(o.plain, arg)
		}
	}
	return o
}

func (o options) has(names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { _, given := o.given[name]; return given })
}

func (o options) value(names ...string) string {
	for _, name := range names {
		if value := o.given[name]; value != "" {
			return value
		}
	}
	return ""
}
