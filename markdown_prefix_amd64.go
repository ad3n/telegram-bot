//go:build amd64 && !purego

package bot

const markdownSIMDThreshold = 64

var markdownSSSE3 = supportsSSSE3()

func supportsSSSE3() bool

//go:noescape
func scanMarkdownPlainPrefix(s string) int

func markdownPlainPrefix(s string) int {
	if len(s) < markdownSIMDThreshold || !markdownSSSE3 {
		return 0
	}

	return scanMarkdownPlainPrefix(s)
}
