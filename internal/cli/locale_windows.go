package cli

import "golang.org/x/sys/windows"

var userUILanguage = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")

func systemLanguage() string {
	id, _, _ := userUILanguage.Call()
	// The low ten bits of a LANGID identify its primary language.
	if id&0x3ff == 4 {
		return "zh"
	}
	return "en"
}
