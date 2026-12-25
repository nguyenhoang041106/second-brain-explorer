// Second Brain Explorer shows and searches a folder of markdown notes. It
// never writes to disk and never uses the internet.
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := flag.Int("port", 0, "port to use on this computer (0 picks a free one)")
	quiet := flag.Bool("no-window", false, "do not open a window")
	flag.Parse()

	// 127.0.0.1 can only be reached from this computer.
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		fail("The app could not start: " + err.Error())
	}
	host := l.Addr().String()
	address := "http://" + host + "/"
	handler := NewServer(host, suggestions())
	fmt.Println("Second Brain Explorer is running. It only reads your notes.")
	fmt.Println()
	fmt.Println("If no window opens, open this address in your browser:")
	fmt.Println("   " + address)
	fmt.Println()
	fmt.Println("Close this black window to stop the app.")
	if !*quiet {
		go showWindow(address)
	}
	fail(http.Serve(l, handler).Error())
}

func fail(why string) {
	fmt.Println(why)
	fmt.Println("Press Enter to close.")
	fmt.Scanln()
	os.Exit(1)
}

// suggestions lists the folders to offer on the first screen, if they exist.
func suggestions() []Suggestion {
	var out []Suggestion
	add := func(label, dir string) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			out = append(out, Suggestion{label, dir})
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		add("My Second Brain", filepath.Join(home, "Documents", "Second Brain"))
		add("My Second Brain (OneDrive)", filepath.Join(home, "OneDrive", "Documents", "Second Brain"))
	}
	if exe, err := os.Executable(); err == nil {
		add("Made-up sample notes", filepath.Join(filepath.Dir(exe), "sample-notes"))
	}
	return out
}
