// RexCode.exe — serves the embedded RexCode app + local models folder,
// opens it in the default browser. Models downloaded in-app are cached by
// the browser; the preinstalled RexCoder Mini lives in ./models next to exe.
package main

import (
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

//go:embed index.html
var indexHTML []byte

func main() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	modelsDir := filepath.Join(dir, "models")
	os.MkdirAll(modelsDir, 0o755)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	mux.Handle("/models/", http.StripPrefix("/models/", http.FileServer(http.Dir(modelsDir))))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("RexCode could not start:", err)
		fmt.Println("Press Enter to exit.")
		fmt.Scanln()
		return
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Println("🦖 RexCode is running at", url)
	fmt.Println("Rexy says hi! Keep this window open while you code. Close it to stop RexCode.")
	openBrowser(url)
	http.Serve(ln, mux)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}
