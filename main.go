package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"gopkg.in/ini.v1"
)

func readLinksFromINI(path string) ([]string, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, err
	}

	section := cfg.Section("youtube_links")
	links := []string{}

	for _, key := range section.Keys() {
		links = append(links, key.String())
	}

	for _, key := range section.KeyStrings() {
		link := section.Key(key).String()
		links = append(links, link)
	}

	return links, nil
}

func downloadMP3(link string) error {
	cmd := exec.Command("yt-dlp",
		"-x",
		"--audio-format", "mp3",
		"--audio-quality", "192K",
		link,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func main() {
	links, err := readLinksFromINI("links.ini")
	if err != nil {
		log.Fatalf("Fehler beim Einlesen der INI-Datei: %v", err)
	}

	if len(links) == 0 {
		log.Println("Keine Links gefunden.")
		return
	}

	for _, link := range links {
		fmt.Printf("Verarbeite: %s\n", link)
		err := downloadMP3(link)
		if err != nil {
			log.Printf("Fehler beim Herunterladen von %s: %v\n", link, err)
		}
	}
}
