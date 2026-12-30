package brand

import _ "embed"

const Name = "开卷"

//go:embed icon.png
var IconPNG []byte

func WindowTitle(fileBase string) string {
	if fileBase == "" {
		return Name
	}
	return fileBase + " — " + Name
}
