package output

import "github.com/fatih/color"

func PrintError(v string) {
	color.Red(v)
}

func PrintSuccess(v string) {
	color.Green(v)
}

func PrintInfo(v string) {
	color.Blue(v)
}

func PrintWarning(v string) {
	color.Yellow(v)
}
