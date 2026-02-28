package main

type CgContext struct {
	indent string
	newline string
}

func multiWr(write func(int, string), indentCount int, before string, betweenLines []string, after string) {
	if len(betweenLines) == 0 {
		write(indentCount, before+after)
		return
	}
	for i, line := range betweenLines {
		if len(betweenLines) == 1 {
			write(indentCount, before+line+after)
		} else if i == 0 {
			write(indentCount, before+line)
		} else if i == len(betweenLines)-1 {
			write(indentCount, line+after)
		} else {
			write(indentCount, line)
		}
	}
}