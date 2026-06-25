package main

import "strings"

func RenderLine(text string, banner map[rune][]string) []string {
	lines := make([]string, 8)
	for _, r := range text {
		art, ok := banner[r]
		if !ok {
			continue
		}
		for i := 0; i < 8; i++ {
			lines[i] += art[i]
		}
	}
	return lines
}

func GenerateArt(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}

	input = strings.ReplaceAll(input, "\r\n", `\n`)
	input = strings.ReplaceAll(input, "\n", `\n`)

	parts := strings.Split(input, `\n`)
	var out strings.Builder
	for i, part := range parts {
		if part == "" {
			if i < len(parts)-1 {
				out.WriteString("\n")
			}
			continue
		}
		for _, line := range RenderLine(part, banner) {
			out.WriteString(line + "\n")
		}
	}
	return out.String()
}
