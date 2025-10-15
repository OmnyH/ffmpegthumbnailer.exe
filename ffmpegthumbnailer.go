package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	args := os.Args[1:]
	var input, output, size, timeArg string
	size = "300"
	timeArg = "5%"

	// Parse arguments
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-i":
			i++
			input = args[i]
		case "-o":
			i++
			output = args[i]
		case "-s":
			i++
			size = args[i]
		case "-t":
			i++
			timeArg = args[i]
		}
	}

	// Calculate timestamp if percentage
	timestamp := timeArg
	if strings.HasSuffix(timeArg, "%") {
		percentStr := strings.TrimSuffix(timeArg, "%")
		p, _ := strconv.ParseFloat(percentStr, 64)
		cmd := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration",
			"-of", "default=noprint_wrappers=1:nokey=1", input)
		out, _ := cmd.Output()
		duration, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
		seconds := int(duration * p / 100.0)
		h := seconds / 3600
		m := (seconds % 3600) / 60
		s := seconds % 60
		timestamp = fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}

	// Build ffmpeg command
	cmd := exec.Command("ffmpeg", "-y", "-ss", timestamp, "-i", input, "-frames:v", "1",
		"-vf", fmt.Sprintf("scale=%s:-1", size), output)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur ffmpegthumbnailer wrapper: %v\n", err)
		os.Exit(1)
	}
}
