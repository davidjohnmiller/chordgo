package chordpro

import "strings"

func Fix(input string) string {
	lines := strings.SplitAfter(input, "\n")
	var fixed strings.Builder
	openSection := ""
	newline := "\n"
	if strings.Contains(input, "\r\n") {
		newline = "\r\n"
	}

	for _, line := range lines {
		if line == "" {
			continue
		}
		lineEnding := ""
		content := line
		if strings.HasSuffix(content, "\r\n") {
			lineEnding = "\r\n"
			content = strings.TrimSuffix(content, "\r\n")
		} else if strings.HasSuffix(content, "\n") {
			lineEnding = "\n"
			content = strings.TrimSuffix(content, "\n")
		}

		if section, title, ok := sectionHeading(content); ok {
			closeSection(&fixed, openSection, newline)
			fixed.WriteString("{start_of_")
			fixed.WriteString(section)
			if section != "chorus" || !strings.EqualFold(title, "Chorus") {
				fixed.WriteString(": ")
				fixed.WriteString(title)
			}
			fixed.WriteByte('}')
			fixed.WriteString(lineEnding)
			openSection = section
			continue
		}

		if name, _, ok := parseDirective(content); ok {
			if strings.HasPrefix(name, "start_of_") {
				closeSection(&fixed, openSection, newline)
				openSection = ""
			} else if strings.TrimPrefix(name, "end_of_") != name &&
				strings.TrimPrefix(name, "end_of_") == openSection {
				openSection = ""
			}
		}
		fixed.WriteString(line)
	}

	if openSection != "" {
		if !strings.HasSuffix(input, "\n") {
			fixed.WriteString(newline)
		}
		closeSection(&fixed, openSection, "")
		if strings.HasSuffix(input, "\n") {
			fixed.WriteString(newline)
		}
	}
	return fixed.String()
}

func closeSection(output *strings.Builder, section, newline string) {
	if section == "" {
		return
	}
	output.WriteString("{end_of_")
	output.WriteString(section)
	output.WriteByte('}')
	output.WriteString(newline)
}

func sectionHeading(line string) (section, title string, ok bool) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) == 0 {
		return "", "", false
	}

	switch strings.ToLower(fields[0]) {
	case "intro":
		if len(fields) == 1 {
			return "intro", "Intro", true
		}
	case "tag":
		if len(fields) == 1 {
			return "tag", "Tag", true
		}
	case "chorus":
		if len(fields) == 1 {
			return "chorus", "Chorus", true
		}
	case "half-chorus":
		if len(fields) == 1 {
			return "half_chorus", "Half-Chorus", true
		}
	case "verse":
		if len(fields) == 1 {
			return "verse", "Verse", true
		}
		if len(fields) == 2 && isSectionNumber(fields[1]) {
			return "verse", "Verse " + fields[1], true
		}
	case "pre-chorus":
		if len(fields) == 1 {
			return "pre_chorus", "Pre-Chorus", true
		}
		if len(fields) == 2 && isSectionNumber(fields[1]) {
			return "pre_chorus", "Pre-Chorus " + fields[1], true
		}
	}
	return "", "", false
}

func isSectionNumber(value string) bool {
	if value == "" {
		return false
	}
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}
