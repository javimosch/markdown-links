package main
import ("fmt";"os";"path/filepath";"regexp";"strings")
func main() {
	root := "."
	if len(os.Args) > 1 { root = os.Args[1] }
	linkRe := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	fmt.Println("[")
	first := true
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".md") { return nil }
		data, err := os.ReadFile(path)
		if err != nil { return nil }
		matches := linkRe.FindAllStringSubmatch(string(data), -1)
		for _, m := range matches {
			if !first { fmt.Println(",") }; first = false
			text := m[1]; url := m[2]
			if len(text) > 80 { text = text[:80] + "..." }
			isExternal := strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
			fmt.Printf(`{"file":"%s","text":"%s","url":"%s","external":%v}`, path, text, url, isExternal)
		}
		return nil
	})
	fmt.Println("\n]")
}
