package internal

import (
	"fmt"
	"os"
	"strings"
)

func Ascii(sentence string) string {
	content, err := os.ReadFile("banners/standard.txt")

	if err != nil {
		return  fmt.Sprintf("could not read file %s", err)
		
	}
	

	standard := strings.Split(string(content), "\n")

	newSlice := strings.ReplaceAll(sentence, "\\n", "\n")
	strSlice := strings.Split(newSlice, "\n")

	var strBuild strings.Builder

	for _, word := range strSlice {

		if word == "" {
			strBuild.WriteByte('\n')

			continue
		}

		for i := 1; i < 9; i++ {

			for _, ch := range word {
				start := ((int(ch) - 32) * 9) + i

				strBuild.WriteString(standard[start])
			}
			strBuild.WriteByte('\n')
		}
	}

	return strBuild.String()

}
