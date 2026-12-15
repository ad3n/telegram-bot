//go:build !amd64 || purego

package bot

func markdownPlainPrefix(string) int {
	return 0
}
